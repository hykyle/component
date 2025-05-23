package yoloonnx

import (
	"fmt"
	"image"
	"log/slog"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"sync"
	"unsafe"

	"github.com/kyle-hy/zlog"
	ort "github.com/yalue/onnxruntime_go"
	"gocv.io/x/gocv"
)

// Config minio配置项
type Config struct {
	Task        string   `json:"task"`        // 模型任务 cls,detect,seg,pose
	ModelPath   string   `json:"modelPaht"`   // 模型权重路径
	OnnxLibPath string   `json:"onnxLibPath"` // onnx的依赖库路径
	Classes     []string `json:"classes"`     // 对象标签列表
	KeyPointNum int64    `json:"keyPointNum"` // 关键点数量
	UseGPU      int      `json:"useGPU"`      // 使用GPU的编号，0表示不使用GPU
}

// NewYolo 创建一个模型会话
func NewYolo(cfg *Config) *ModelSession {
	ncs := int64(len(cfg.Classes))
	se, err := Init(cfg.Task, cfg.ModelPath, nil, cfg.OnnxLibPath, GetYoloDim(ncs, cfg.KeyPointNum), cfg.UseGPU, false)
	if err != nil {
		panic(err)
	}
	return se
}

// GetYoloDim 计算yolo模型输出的维度
func GetYoloDim(nc, kp int64) int64 {
	return 4 + nc + kp*3
}

// getSharedLibPath 获取对应系统的共享库路径
// TODO GPU版本库依赖问题
func getSharedLibPath(libPath string, useGPU bool) string {
	if runtime.GOOS == "windows" {
		if runtime.GOARCH == "amd64" {
			if useGPU {
				return filepath.Join(libPath, "onnxruntime_gpu.dll")
			}
			return filepath.Join(libPath, "onnxruntime.dll")
		}
	}
	if runtime.GOOS == "darwin" {
		if runtime.GOARCH == "arm64" {
			return filepath.Join(libPath, "onnxruntime_arm64.dylib")
		}
		return filepath.Join(libPath, "onnxruntime_amd64.dylib")

	}
	if runtime.GOOS == "linux" {
		if runtime.GOARCH == "arm64" {
			if useGPU {
				return filepath.Join(libPath, "onnxruntime_arm64_gpu.so")
			}
			return filepath.Join(libPath, "onnxruntime_arm64.so")
		}
		if useGPU {
			return filepath.Join(libPath, "onnxruntime_gpu.so")
		}
		return filepath.Join(libPath, "onnxruntime.so")
	}
	panic("Unable to find a version of the onnxruntime library supporting this system.")
}

// Init 初始化onnx会话
// nckp = bbox+classes+kp(num*dim)=4+36+2*3
func Init(task, modelPath string, onnxData []byte, libpath string, nckp int64, useGPU int, useCoreML bool) (*ModelSession, error) {
	libpath = getSharedLibPath(libpath, (useGPU > 0))
	ort.SetSharedLibraryPath(libpath)
	err := ort.InitializeEnvironment()
	if err != nil {
		zlog.Error(err.Error())
		return nil, fmt.Errorf("Error initializing ORT environment: %w", err)
	}

	inputShape := ort.NewShape(1, 3, 640, 640)
	inputTensor, err := ort.NewEmptyTensor[float32](inputShape)
	if err != nil {
		zlog.Error(err.Error())
		return nil, fmt.Errorf("Error creating input tensor: %w", err)
	}
	outputShape := ort.NewShape(1, nckp, 8400) // yolov8的输出 bbox+classes
	outputTensor, err := ort.NewEmptyTensor[float32](outputShape)
	if err != nil {
		zlog.Error(err.Error())
		inputTensor.Destroy()
		return nil, fmt.Errorf("Error creating output tensor: %w", err)
	}

	// 图像分割掩码相关向量
	output1Shape := ort.NewShape(1, 32, 160, 160) // yolo的mask shape
	output1Tensor, err := ort.NewEmptyTensor[float32](output1Shape)
	if err != nil {
		slog.Error(err.Error())
		inputTensor.Destroy()
		outputTensor.Destroy()
		return nil, fmt.Errorf("Error creating output tensor: %w", err)
	}

	options, err := ort.NewSessionOptions()
	if err != nil {
		zlog.Error(err.Error())
		inputTensor.Destroy()
		outputTensor.Destroy()
		output1Tensor.Destroy()
		return nil, fmt.Errorf("Error creating ORT session options: %w", err)
	}
	defer options.Destroy()

	// If CoreML is enabled, append the CoreML execution provider
	if useCoreML {
		err = options.AppendExecutionProviderCoreML(0)
		if err != nil {
			zlog.Error(err.Error())
			inputTensor.Destroy()
			outputTensor.Destroy()
			output1Tensor.Destroy()
			return nil, fmt.Errorf("Error enabling CoreML: %w", err)
		}
	}
	if useGPU > 0 {
		cudaOptions, err := ort.NewCUDAProviderOptions()
		if err != nil {
			zlog.Error(err.Error())
			return nil, fmt.Errorf("Error creating CUDA options: %w", err)
		}
		defer cudaOptions.Destroy()

		// This is a clunky API, but it reflects how the underlying C API sets CUDA options.
		deviceID := strconv.Itoa(useGPU - 1)
		err = cudaOptions.Update(map[string]string{"device_id": deviceID})
		if err != nil {
			zlog.Error(err.Error())
			return nil, fmt.Errorf("Error setting CUDA device ID: %w", err)
		}
		options.AppendExecutionProviderCUDA(cudaOptions)
	}

	var session *ort.AdvancedSession

	if modelPath != "" {
		switch task {
		case "cls", "detect", "pose":
			session, err = ort.NewAdvancedSession(modelPath,
				[]string{"images"}, []string{"output0"},
				[]ort.ArbitraryTensor{inputTensor},
				[]ort.ArbitraryTensor{outputTensor},
				options)
		case "seg":
			session, err = ort.NewAdvancedSession(modelPath,
				[]string{"images"}, []string{"output0", "output1"},
				[]ort.ArbitraryTensor{inputTensor},
				[]ort.ArbitraryTensor{outputTensor, output1Tensor},
				options)
		}
	} else if len(onnxData) != 0 {
		switch task {
		case "cls", "detect", "pose":
			session, err = ort.NewAdvancedSessionWithONNXData(onnxData,
				[]string{"images"}, []string{"output0"},
				[]ort.ArbitraryTensor{inputTensor},
				[]ort.ArbitraryTensor{outputTensor},
				options)
		case "seg":
			session, err = ort.NewAdvancedSessionWithONNXData(onnxData,
				[]string{"images"}, []string{"output0", "output1"},
				[]ort.ArbitraryTensor{inputTensor},
				[]ort.ArbitraryTensor{outputTensor, output1Tensor},
				options)
		}
	}
	if err != nil {
		inputTensor.Destroy()
		outputTensor.Destroy()
		output1Tensor.Destroy()
		return nil, fmt.Errorf("Error creating ORT session: %w", err)
	}

	modelSession := &ModelSession{
		Task:    task,
		Session: session,
		Input:   inputTensor,
		Output:  outputTensor,
		Output1: output1Tensor,
	}

	return modelSession, nil
}

// ModelSession onnx会话
type ModelSession struct {
	lock    sync.Mutex // 并发调用同一个sessio会导致GPU100%卡死(实测)
	Task    string     // 模型任务类型
	Session *ort.AdvancedSession
	Input   *ort.Tensor[float32]
	Output  *ort.Tensor[float32]
	Output1 *ort.Tensor[float32]
}

// Run 运行模型推理
func (ms *ModelSession) Run() error {
	return ms.Session.Run()
}

// Destroy 销毁会话
func (ms *ModelSession) Destroy() {
	ms.Input.Destroy()
	ms.Output.Destroy()
	ms.Output1.Destroy()
	ms.Session.Destroy()
}

// 泛型函数：将一个切片转换为另一种类型的切片
func convertSlice[T, U any](source []T) []U {
	// 获取 source 切片的长度
	result := make([]U, len(source))

	// 使用 reflect 对象进行类型转换
	for i, v := range source {
		result[i] = reflect.ValueOf(v).Convert(reflect.TypeOf(result[i])).Interface().(U)
	}

	return result
}

// Float32ToMat 转gocv.Mat格式
func Float32ToMat(data []float32, sizes []int) (gocv.Mat, error) {
	byteData := make([]byte, len(data)*4) // 每个 float32 占 4 字节
	for i, v := range data {
		*(*float32)(unsafe.Pointer(&byteData[i*4])) = v // 将每个 float32 转换为 []byte
	}
	return gocv.NewMatWithSizesFromBytes(sizes, gocv.MatTypeCV32F, byteData)
}

// Predict 预测
func (ms *ModelSession) Predict(pic image.Image, names []string, conf, iouConf float32) ([]*BBox, error) {
	// 获取图像的边界
	bounds := pic.Bounds()
	width := bounds.Dx()  // 宽度
	height := bounds.Dy() // 高度

	ms.lock.Lock()
	defer ms.lock.Unlock()

	// 预处理图像数据
	e := PrepareInput(pic, ms.Input)
	if e != nil {
		zlog.Error(e.Error())
		return nil, e
	}

	// onnx推理
	e = ms.Run()
	if e != nil {
		zlog.Error(e.Error())
		return nil, e
	}

	// 图像分割
	if ms.Task == "seg" {
		shape0 := ms.Output.GetShape()
		sizes0 := convertSlice[int64, int](shape0)
		output0, _ := Float32ToMat(ms.Output.GetData(), sizes0[1:])

		shape1 := ms.Output1.GetShape()
		sizes1 := convertSlice[int64, int](shape1)
		output1, _ := Float32ToMat(ms.Output1.GetData(), sizes1[1:])

		boxes := ProcessOutputSeg(names, &output0, &output1, width, height, 0.5)
		return boxes, nil
	}

	if ms.Task == "cls" {
		// 图像分类
		boxes := ProcessOutputCLS(names, ms.Output.GetData(), conf)
		return boxes, nil
	}

	// 目标检测detect 或 关键点检测cls
	boxes := ProcessOutput(names, ms.Output.GetData(), ms.Task, width, height, conf, iouConf)
	return boxes, nil
}
