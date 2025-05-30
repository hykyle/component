package casbininst

import (
	"fmt"
	"strings"
)

// 系统默认的组合起始id
var sysTentantID = 10000

// SetSysTentantID 若系统租户ID不是默认的10000，
// 则需要在系统初始化时通过业务逻辑调用设置该值
func SetSysTentantID(tid int) {
	if tid <= 0 {
		return
	}

	sysTentantID = tid
}

// domMenu 获取租户的菜单域
func domMenu(tentantID int64) string {
	return fmt.Sprintf("domain_%d_menu", tentantID)
}

// domFunc 获取租户的功能域
func domFunc(tentantID int64) string {
	return fmt.Sprintf("domain_%d_func", tentantID)
}

// domData 获取租户的数据域
func domData(tentantID int64) string {
	return fmt.Sprintf("domain_%d_data", tentantID)
}

// DomCustom 自定义租户权限的域
func DomCustom(tentantID int64, dom string) string {
	return fmt.Sprintf("domain_%d_%s", tentantID, dom)
}

// DomSysMenu 系统管理租户的菜单域
func DomSysMenu() string {
	return domMenu(int64(sysTentantID))
}

// DomSysFunc 系统管理租户的功能域
func DomSysFunc() string {
	return domFunc(int64(sysTentantID))
}

// DomSysData 系统管理租户的数据域
func DomSysData() string {
	return domData(int64(sysTentantID))
}

// DomMenu 获取菜单域
func DomMenu(tid int64, isOwner bool) string {
	var dom string
	if tid == 0 || isOwner {
		// 游客和租户主的权限由系统管理员授权
		dom = domMenu(int64(sysTentantID))
	} else {
		// 租户客户的权限由租户主授权
		dom = domMenu(tid)
	}

	return dom
}

// DomFunc 获取功能域
func DomFunc(tid int64, isOwner bool) string {
	var dom string
	if tid == 0 || isOwner {
		// 游客和租户主的权限由系统管理员授权
		dom = domFunc(int64(sysTentantID))
	} else {
		// 租户客户的权限由租户主授权
		dom = domFunc(tid)
	}

	return dom
}

// DomData 获取数据域
func DomData(tid int64, isOwner bool) string {
	var dom string
	if tid == 0 || isOwner {
		// 游客和租户主的权限由系统管理员授权
		dom = domData(int64(sysTentantID))
	} else {
		// 租户客户的权限由租户主授权
		dom = domData(tid)
	}

	return dom
}

// DomMenuByRole 根据角色获取菜单域
func DomMenuByRole(tid int64, role string) string {
	// 系统关键角色
	if role == RoleSys() ||
		role == RoleSysTentant() ||
		role == RoleSysGuest() {
		return domMenu(int64(sysTentantID))
	}
	return domMenu(tid)
}

// DomFuncByRole 根据角色获取功能域
func DomFuncByRole(tid int64, role string) string {
	// 系统关键角色
	if role == RoleSys() ||
		role == RoleSysTentant() ||
		role == RoleSysGuest() {
		return domFunc(int64(sysTentantID))
	}
	return domFunc(tid)
}

// DomDataByRole 根据角色获取数据域
func DomDataByRole(tid int64, role string) string {
	// 系统关键角色
	if role == RoleSys() ||
		role == RoleSysTentant() ||
		role == RoleSysGuest() {
		return domData(int64(sysTentantID))
	}
	return domData(tid)
}

// IsDomMenu 判断是否为菜单域
func IsDomMenu(dom string) bool {
	return strings.HasPrefix(dom, "domain_") && strings.HasSuffix(dom, "_menu")
}

// IsDomFunc 判断是否为功能域
func IsDomFunc(dom string) bool {
	return strings.HasPrefix(dom, "domain_") && strings.HasSuffix(dom, "_func")
}

// IsDomData 判断是否为数据域
func IsDomData(dom string) bool {
	return strings.HasPrefix(dom, "domain_") && strings.HasSuffix(dom, "_data")
}
