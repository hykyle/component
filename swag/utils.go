package swag

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

// 	提取gin路由路径列表
func getRoutes(routesInfo gin.RoutesInfo) []string {
	routes := make([]string, 0, len(routesInfo))
	for _, r := range routesInfo {
		if strings.HasSuffix(r.Path, "/swagger/*any") {
			continue
		}
		p := r.Path + " " + strings.ToLower(r.Method)
		routes = append(routes, p)
	}
	return routes
}

func checkExceptPath(routes, swagPath []string) ([]string, error) {
	except := []string{}
	for _, r := range routes {
		found := false
		for _, path := range swagPath {
			if strings.HasSuffix(r, path) {
				found = true
				break
			}
		}
		if !found {
			except = append(except, r)
		}
	}

	if len(except) > 0 {
		return except, fmt.Errorf("swag path not match")
	}
	return nil, nil
}
