# checker示例


checker的设计目的，是针对接口协议和库表模型的数据转换，经常因为结构体字段的增删而遗漏修改转换逻辑。因此，设计checker检测器，做源对象做全字段处理的覆盖检测。

```go
package main

import (
	"fmt"
	"your-project/checker" // 替换成你的包路径
)

// 源对象（用来拷贝的源结构体）
type Source struct {
	ID   int
	Name string
	Age  int
	Addr string // 这个字段我们选择忽略
}

// 目标对象
type Destination struct {
	ID   int
	Name string
	Age  int
	Addr string
}

func main() {
    src := &Source{ID: 1, Name: "小明", Age: 18, Addr: "北京"}
    var dst Destination

    ck := checker.NewFieldChecker(src)

    // 赋值
    checker.Bind(ck, &dst.ID, &src.ID)
    checker.Bind(ck, &dst.Name, &src.Name)
    checker.Bind(ck, &dst.Age, &src.Age)

    // 显示忽律
    checker.Ignore(ck, &src.Addr)

    // 检查遗漏字段
    unprocessed := checker.Validate(ck)
    if len(unprocessed) > 0 {
        panic(fmt.Sprintf("漏处理字段：%v", unprocessed))
    }
}
```