package casbininst

import "fmt"

// Role 角色名称格式
func Role(tentantID int64, roleName string) string {
	return fmt.Sprintf("role_%d_%s", tentantID, roleName)
}

// RoleDept 部门角色名称格式
func RoleDept(tentantID, deptID int64) string {
	return fmt.Sprintf("role_%d_dept_%d", tentantID, deptID)
}

// Admin 平台系统超级管理员
func Admin() string {
	return "admin"
}

// Sys 平台系统管理员
func Sys() string {
	return "sys"
}

// SysTentant 平台系统的租户
func SysTentant() string {
	return "sys_tentant"
}

// SysGuest 平台系统的游客
func SysGuest() string {
	return "sys_guest"
}

// RoleSys 平台系统管理员角色
func RoleSys() string {
	return "role_sys"
}

// RoleSysTentant 平台系统的租户角色
func RoleSysTentant() string {
	return "role_sys_tentant"
}

// RoleSysGuest 平台系统的游客角色
func RoleSysGuest() string {
	return "role_sys_guest"
}
