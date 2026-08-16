package api

import "github.com/buexplain/zckg/zchttp"

// UserListReq 用户列表：演示 query 绑定、default 默认值与分页。
type UserListReq struct {
	zchttp.OpenAPIMeta `tags:"用户管理" summary:"用户列表" description:"分页查询用户列表，演示 query 参数绑定与默认值"`
	Page               int `form:"page" default:"1" description:"页码"`
	Size               int `form:"size" default:"10" description:"每页数量"`
}

// UserListRes 用户列表响应。
type UserListRes struct {
	Total int        `json:"total" description:"总记录数"`
	Items []UserItem `json:"items" description:"用户列表"`
}

// UserItem 对外展示的用户条目。
type UserItem struct {
	Id        int64  `json:"id" description:"用户ID"`
	Name      string `json:"name" description:"姓名"`
	Email     string `json:"email" description:"邮箱"`
	Age       int    `json:"age" description:"年龄"`
	CreatedAt string `json:"createdAt" description:"创建时间"`
}

// UserDetailReq 用户详情：演示路径参数绑定。
type UserDetailReq struct {
	zchttp.OpenAPIMeta `tags:"用户管理" summary:"用户详情"`
	Id                 int64 `json:"id" description:"用户ID"`
}

// UserDetailRes 用户详情响应。
type UserDetailRes struct {
	User UserItem `json:"user"`
}

// UserCreateReq 创建用户：演示 JSON body 绑定、nonzero 校验与业务校验接口。
type UserCreateReq struct {
	zchttp.OpenAPIMeta `tags:"用户管理" summary:"创建用户"`
	Name               string `json:"name" nonzero:"true" description:"姓名" example:"张三"`
	Email              string `json:"email" nonzero:"true" description:"邮箱" example:"zhangsan@example.com"`
	Age                int    `json:"age" description:"年龄" example:"25"`
}

// Validate 业务校验：年龄不能为负数（超出 nonzero 声明式校验能力的示例）。
func (r UserCreateReq) Validate() error {
	if r.Age < 0 {
		return zchttp.NewValidationError("age", "年龄不能为负数", nil)
	}
	return nil
}

// UserCreateRes 创建用户响应。
type UserCreateRes struct {
	User UserItem `json:"user"`
}

// UserUpdateReq 更新用户：指针字段区分「未传」与「传零值」，演示部分更新。
type UserUpdateReq struct {
	zchttp.OpenAPIMeta `tags:"用户管理" summary:"更新用户"`
	Id                 int64   `json:"id" description:"用户ID"`
	Name               *string `json:"name" description:"姓名"`
	Email              *string `json:"email" description:"邮箱"`
	Age                *int    `json:"age" description:"年龄"`
}

// UserUpdateRes 更新用户响应。
type UserUpdateRes struct {
	User UserItem `json:"user"`
}

// UserDeleteReq 删除用户。
type UserDeleteReq struct {
	zchttp.OpenAPIMeta `tags:"用户管理" summary:"删除用户"`
	Id                 int64 `json:"id" description:"用户ID"`
}

// UserDeleteRes 删除用户响应。
type UserDeleteRes struct {
	Id int64 `json:"id"`
}
