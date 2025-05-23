package yoloonnx

import (
	"image"
)

// Point 二维坐标点
type Point struct {
	X, Y  int
	Score float32 `json:"score,omitempty"` // 置信度
}

// BBox 边界框及关键点(目标检测， 图像分割, 关键点检测)
type BBox struct {
	Label          string  // 标签
	Confidence     float32 // 置信度
	X1, Y1, X2, Y2 int32   // 左上右下定点
	Points         []Point `json:"points,omitempty"`  // 关键点坐标xyc
	Polygon        []Point `json:"polygon,omitempty"` // 图像分割多边形
}

// This loses precision, but recall that the BBox has already been
// scaled up to the original image's dimensions. So, it will only lose
// fractional pixels around the edges.
func (b *BBox) toRect() image.Rectangle {
	return image.Rect(int(b.X1), int(b.Y1), int(b.X2), int(b.Y2)).Canon()
}

// Returns the area of b in pixels, after converting to an image.Rectangle.
func (b *BBox) rectArea() int {
	size := b.toRect().Size()
	return size.X * size.Y
}

func (b *BBox) intersection(other *BBox) float32 {
	r1 := b.toRect()
	r2 := other.toRect()
	intersected := r1.Intersect(r2).Canon().Size()
	return float32(intersected.X * intersected.Y)
}

func (b *BBox) union(other *BBox) float32 {
	intersectArea := b.intersection(other)
	totalArea := float32(b.rectArea() + other.rectArea())
	return totalArea - intersectArea
}

// IOU This won't be entirely precise due to conversion to the integral rectangles
// from the image.Image library, but we're only using it to estimate which
// boxes are overlapping too much, so some imprecision should be OK.
func (b *BBox) IOU(other *BBox) float32 {
	return b.intersection(other) / b.union(other)
}
