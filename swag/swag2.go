package swag

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-openapi/loads"
	"github.com/go-openapi/spec"
	"github.com/kyle-hy/zlog"
)

// CheckSwag2URL 检查swag2.0 url与gin路由是否对应，返回对不上的swag路由
func CheckSwag2URL(routesInfo gin.RoutesInfo, filepath string) ([]string, error) {
	// gin路由
	routes := getRoutes(routesInfo)

	// 读取swag2文件
	doc, err := loads.Spec(filepath)
	if err != nil {
		zlog.Warn(err.Error())
		return nil, err
	}

	// swag 路由
	swagPath := []string{}
	p := doc.OrigSpec().SwaggerProps.Paths
	for path, info := range p.Paths {
		path = strings.ReplaceAll(path, "{", ":")
		path = strings.ReplaceAll(path, "}", "")

		methos := getMethodsV2(info)
		for _, m := range methos {
			p := path + " " + m
			swagPath = append(swagPath, p)
		}
	}

	// 检查swag覆盖
	return checkExceptPath(routes, swagPath)
}

func getMethodsV2(t spec.PathItem) []string {
	methods := []string{}
	if t.Delete != nil {
		methods = append(methods, "delete")
	}
	if t.Get != nil {
		methods = append(methods, "get")
	}
	if t.Head != nil {
		methods = append(methods, "head")
	}
	if t.Options != nil {
		methods = append(methods, "options")
	}
	if t.Patch != nil {
		methods = append(methods, "patch")
	}
	if t.Post != nil {
		methods = append(methods, "post")
	}
	if t.Put != nil {
		methods = append(methods, "put")
	}

	return methods
}
