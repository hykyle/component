package swag

import (
	"strings"

	oas3 "github.com/getkin/kin-openapi/openapi3"
	"github.com/gin-gonic/gin"
	"github.com/kyle-hy/zlog"
)

// CheckSwag3URL 检查swag3.0 url与gin路由是否对应，返回对不上的swag路由
func CheckSwag3URL(routesInfo gin.RoutesInfo, filepaht string) ([]string, error) {
	// gin路由
	routes := getRoutes(routesInfo)

	// swag 路由
	spec, err := oas3.NewLoader().LoadFromFile(filepaht)
	if err != nil {
		zlog.Warn(err.Error())
		return nil, err
	}
	swagPath := make([]string, 0, len(spec.Paths.Map()))
	for path, info := range spec.Paths.Map() {
		path = strings.ReplaceAll(path, "{", ":")
		path = strings.ReplaceAll(path, "}", "")
		methos := getMethodsV3(info)
		for _, m := range methos {
			p := path + " " + m
			swagPath = append(swagPath, p)
		}
	}

	// 检查swag覆盖
	return checkExceptPath(routes, swagPath)
}

func getMethodsV3(t *oas3.PathItem) []string {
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
	if t.Trace != nil {
		methods = append(methods, "trace")
	}

	return methods
}
