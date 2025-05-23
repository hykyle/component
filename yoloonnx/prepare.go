package yoloonnx

import (
	"fmt"
	"image"
	"math"
	"os"
	"sort"

	"github.com/nfnt/resize"
	ort "github.com/yalue/onnxruntime_go"
	"gocv.io/x/gocv"
)

// ReadImage 读取图片文件
func ReadImage(filePath string) (image.Image, int, int, error) {
	f, e := os.Open(filePath)
	if e != nil {
		return nil, 0, 0, fmt.Errorf("Error opening %s: %w", filePath, e)
	}
	defer f.Close()

	pic, _, e := image.Decode(f)
	if e != nil {
		return nil, 0, 0, fmt.Errorf("Error decoding %s: %w", filePath, e)
	}

	width := pic.Bounds().Canon().Dx()
	height := pic.Bounds().Canon().Dy()
	return pic, width, height, nil
}

// PrepareInput 转换图片格式为yolov8的张量
func PrepareInput(pic image.Image, dst *ort.Tensor[float32]) error {
	data := dst.GetData()
	channelSize := 640 * 640
	if len(data) < (channelSize * 3) {
		return fmt.Errorf("Destination tensor only holds %d floats, needs "+
			"%d (make sure it's the right shape!)", len(data), channelSize*3)
	}
	redChannel := data[0:channelSize]
	greenChannel := data[channelSize : channelSize*2]
	blueChannel := data[channelSize*2 : channelSize*3]

	// Resize the image to 640x640 using Lanczos3 algorithm
	pic = resize.Resize(640, 640, pic, resize.Lanczos3)
	i := 0
	for y := 0; y < 640; y++ {
		for x := 0; x < 640; x++ {
			r, g, b, _ := pic.At(x, y).RGBA()
			redChannel[i] = float32(r>>8) / 255.0
			greenChannel[i] = float32(g>>8) / 255.0
			blueChannel[i] = float32(b>>8) / 255.0
			i++
		}
	}
	return nil
}

// ProcessOutput 提取yolo的数据输出
func ProcessOutput(classes []string, output []float32, task string, width, height int, confidence, iouConf float32) []*BBox {
	var classID int         // 对象id
	var probability float32 // 置信度
	nc := len(classes)
	bboxes := make([]*BBox, 0, 8400) // 编辑框列表

	// 计算关键点数量
	kpNum := (len(output)/8400 - (4 + nc)) / 3

	// 计算缩放因子
	wf := float32(width) / 640
	hf := float32(height) / 640

	// Iterate through the output array, considering 8400 indices
	for idx := 0; idx < 8400; idx++ {
		// 提取对象id和置信度
		probability = -1e9
		for col := 0; col < nc; col++ {
			currentProb := output[8400*(col+4)+idx]
			if currentProb > probability {
				probability = currentProb
				classID = col
			}
		}

		// 按置信度过滤
		if probability < confidence {
			continue
		}

		// 提取对象边界框
		xc, yc := output[idx], output[8400+idx]
		w, h := output[2*8400+idx], output[3*8400+idx]
		x1 := (xc - w/2) * wf
		y1 := (yc - h/2) * hf
		x2 := (xc + w/2) * wf
		y2 := (yc + h/2) * hf

		// 提取关键点
		points := []Point{}
		if task == "pose" {
			for pidx := 0; pidx < kpNum*3; pidx += 3 {
				x := output[8400*(nc+4+pidx)+idx]
				y := output[8400*(nc+4+pidx+1)+idx]
				c := output[8400*(nc+4+pidx+2)+idx]
				if c < confidence {
					x, y, c = 0, 0, 0
				} else {
					x = x * wf
					y = y * hf
				}
				points = append(points, Point{X: int(x), Y: int(y), Score: c})
			}
		}

		// Append the bounding box to the result
		bboxes = append(bboxes, &BBox{
			Label:      classes[classID],
			Confidence: probability,
			X1:         int32(x1),
			Y1:         int32(y1),
			X2:         int32(x2),
			Y2:         int32(y2),
			Points:     points,
			Polygon:    []Point{},
		})
	}

	// Sort the bounding boxes by probability
	sort.Slice(bboxes, func(i, j int) bool {
		return bboxes[i].Confidence > bboxes[j].Confidence
	})

	// Define a slice to hold the final result
	mergedResults := make([]*BBox, 0, len(bboxes))

	// Iterate through sorted bounding boxes, removing overlaps
	for _, candidateBox := range bboxes {
		overlapsExistingBox := false
		for _, existingBox := range mergedResults {
			if candidateBox.IOU(existingBox) > iouConf {
				overlapsExistingBox = true
				break
			}
		}
		if !overlapsExistingBox {
			mergedResults = append(mergedResults, candidateBox)
		}
	}

	// This will still be in sorted order by confidence
	return mergedResults
}

// NormalizePoint .
func NormalizePoint[T float32 | float64](_pt T, imageMax int) int {
	pt := int(math.Round(float64(_pt)))
	if pt < 0 {
		pt = 0
	}
	if pt > imageMax {
		pt = imageMax
	}
	return pt
}

// ToPoint 类型转换
func ToPoint(ips []image.Point) []Point {
	ps := make([]Point, len(ips))
	for idx, ip := range ips {
		ps[idx] = Point{X: ip.X, Y: ip.Y}
	}
	return ps
}

// SegmentObject .
type SegmentObject struct {
	ID    int
	Label string
	Score float32
	Box   image.Rectangle
	Mask  []image.Point
}

// ProcessOutputSeg 图像分割结果处理，设计到output0，output1掩码向量的运算
func ProcessOutputSeg(labels []string, _output0, output1 *gocv.Mat, imageWidth, imageHeight int, thresh float32) []*BBox {
	xf, yf := float32(imageWidth/640), float32(imageHeight/640)
	output0 := _output0.T() // [116 8400] => [8400 116]
	_output0.Close()
	defer func() {
		output0.Close()
		output1.Close()
	}()

	objs := []*BBox{}
	sizes0 := output0.Size() // [8400 116]
	sizes1 := output1.Size() // [32 160 160]

	rows := sizes0[0]                // 8400
	totalSize := sizes0[1]           // 116
	maskSize := sizes1[0]            // 32
	maskHeight := sizes1[1]          // 160
	nameSize := totalSize - maskSize // 116 - 32

	boxes := make([]image.Rectangle, 0, rows)
	scores := make([]float32, 0, rows)
	classIds := make([]int, 0, rows)
	originIdx := make([]int, 0, rows)

	for index := 0; index < rows; index++ {
		func() {
			row := output0.RowRange(index, index+1)
			defer row.Close()

			classes := row.ColRange(4, nameSize)
			defer classes.Close()

			_, maxScore, _, maxLoc := gocv.MinMaxLoc(classes)
			if maxScore < thresh {
				return
			}

			xc := row.GetFloatAt(0, 0)
			yc := row.GetFloatAt(0, 1)
			w := row.GetFloatAt(0, 2)
			h := row.GetFloatAt(0, 3)

			x1 := NormalizePoint((xc-w*0.5)*xf, imageWidth)
			y1 := NormalizePoint((yc-h*0.5)*yf, imageHeight)
			x2 := NormalizePoint((xc+w*0.5)*xf, imageWidth)
			y2 := NormalizePoint((yc+h*0.5)*yf, imageHeight)

			boxes = append(boxes, image.Rect(x1, y1, x2, y2))
			scores = append(scores, maxScore)
			classIds = append(classIds, maxLoc.X)
			originIdx = append(originIdx, index)
		}()
	}

	if len(boxes) == 0 {
		return objs
	}

	indices := gocv.NMSBoxes(boxes, scores, thresh, 0.5)
	output1Reshape := output1.Reshape(output1.Channels(), maskSize) // [32 160 160] => [32 25600]
	defer output1Reshape.Close()
	for _, idx := range indices {
		originIndex := originIdx[idx]
		box := boxes[idx]
		func() {
			row := output0.RowRange(originIndex, originIndex+1) // [8400 116] => [1 116]
			col := row.ColRange(nameSize, totalSize)            // [1 116] => [1 32]
			row.Close()

			mask := col.MultiplyMatrix(output1Reshape)
			col.Close()

			maskReshape := mask.Reshape(mask.Channels(), maskHeight)
			mask.Close()

			gocv.Resize(maskReshape, &maskReshape, image.Pt(imageWidth, imageHeight), 0, 0, gocv.InterpolationDefault)

			maskRegion := maskReshape.Region(box)
			maskReshape.Close()
			defer maskRegion.Close()

			gocv.Threshold(maskRegion, &maskRegion, 1, 255, gocv.ThresholdBinary)
			maskRegion.ConvertTo(&maskRegion, gocv.MatTypeCV8U)
			ptsVec := gocv.FindContours(maskRegion, gocv.RetrievalExternal, gocv.ChainApproxSimple)
			defer ptsVec.Close()

			maxAreaIdx := -1
			maxArea := -1.0
			for i := 0; i < ptsVec.Size(); i++ { // 找出最大面积
				contour := ptsVec.At(i)
				area := gocv.ContourArea(contour)
				if area > maxArea {
					maxAreaIdx = i
					maxArea = area
				}
			}

			pts := []image.Point{}
			if maxAreaIdx >= 0 {
				contour := ptsVec.At(maxAreaIdx)
				pts = contour.ToPoints()
			}

			for i := range pts {
				pts[i].X += box.Min.X
				pts[i].Y += box.Min.Y
			}

			// return pts
			obj := &BBox{
				Label:      labels[classIds[idx]],
				Confidence: scores[idx],
				X1:         int32(box.Min.X),
				Y1:         int32(box.Min.Y),
				X2:         int32(box.Max.X),
				Y2:         int32(box.Max.Y),
				Polygon:    ToPoint(pts),
				Points:     []Point{},
			}
			objs = append(objs, obj)
		}()
	}

	return objs
}

// ProcessOutputCLS 图像分类结果提取
func ProcessOutputCLS(labels []string, output []float32, threshold float32) []*BBox {
	objs := []*BBox{}
	if len(output) == 0 {
		return objs
	}

	maxScore := float32(-1)
	maxIdx := -1
	for i, v := range output {
		if v > maxScore {
			maxIdx = i
			maxScore = v
		}
	}

	if maxScore > threshold {
		bbox := &BBox{
			Label:      labels[maxIdx],
			Confidence: maxScore,
		}
		objs = append(objs, bbox)
		return objs
	}

	return objs
}
