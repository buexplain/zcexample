package controllers

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/buexplain/zcexample/api"
	"github.com/buexplain/zcexample/app/dao"
	"github.com/buexplain/zcexample/app/models"
	"github.com/buexplain/zckg/zchttp"
)

// userItem 把 zcmodel 生成的 Entity 转换为对外展示结构。
func userItem(u models.UsersEntity) api.UserItem {
	createdAt := ""
	if u.CreatedAt != nil {
		createdAt = u.CreatedAt.Format(time.RFC3339)
	}
	return api.UserItem{
		Id:        int64(u.ID),
		Name:      u.Name,
		Email:     u.Email,
		Age:       u.Age,
		CreatedAt: createdAt,
	}
}

// UserList 用户列表：zcdb Builder + Paginate 分页查询。
func UserList(ctx context.Context, req api.UserListReq) (api.UserListRes, error) {
	var users []models.UsersEntity
	total, err := dao.Default().Builder().Table("users").
		OrderBy("id", "desc").
		ForPage(req.Page, req.Size).
		Paginate(ctx, &users)
	if err != nil {
		return api.UserListRes{}, err
	}
	items := make([]api.UserItem, 0, len(users))
	for _, u := range users {
		items = append(items, userItem(u))
	}
	return api.UserListRes{Total: total, Items: items}, nil
}

// UserDetail 用户详情：First 未命中时返回 404。
func UserDetail(ctx context.Context, req api.UserDetailReq) (api.UserDetailRes, error) {
	var u models.UsersEntity
	err := dao.Default().Builder().Table("users").Where("id", "=", req.Id).First(ctx, &u)
	if errors.Is(err, sql.ErrNoRows) {
		w, _ := zchttp.ResponseWriterFromContext(ctx)
		writeJSON(w, http.StatusNotFound, http.StatusNotFound, "user not found")
		return api.UserDetailRes{}, nil
	}
	if err != nil {
		return api.UserDetailRes{}, err
	}
	return api.UserDetailRes{User: userItem(u)}, nil
}

// UserCreate 创建用户：DO 结构体写入（nil 字段自动跳过），InsertGetId 后回读完整记录。
func UserCreate(ctx context.Context, req api.UserCreateReq) (api.UserCreateRes, error) {
	d := dao.Default()
	id, err := d.Builder().Table("users").InsertGetId(ctx, models.UsersDO{
		Name:  req.Name,
		Email: req.Email,
		Age:   req.Age,
	})
	if err != nil {
		return api.UserCreateRes{}, err
	}
	var u models.UsersEntity
	if err := d.Builder().Table("users").Where("id", "=", id).First(ctx, &u); err != nil {
		return api.UserCreateRes{}, err
	}
	return api.UserCreateRes{User: userItem(u)}, nil
}

// UserUpdate 更新用户：DO 的 any 字段仅设置提供的值，其余保持 nil 跳过，实现部分更新。
func UserUpdate(ctx context.Context, req api.UserUpdateReq) (api.UserUpdateRes, error) {
	d := dao.Default()
	var exists models.UsersEntity
	err := d.Builder().Table("users").Where("id", "=", req.Id).First(ctx, &exists)
	if errors.Is(err, sql.ErrNoRows) {
		w, _ := zchttp.ResponseWriterFromContext(ctx)
		writeJSON(w, http.StatusNotFound, http.StatusNotFound, "user not found")
		return api.UserUpdateRes{}, nil
	}
	if err != nil {
		return api.UserUpdateRes{}, err
	}
	data := models.UsersDO{}
	if req.Name != nil {
		data.Name = *req.Name
	}
	if req.Email != nil {
		data.Email = *req.Email
	}
	if req.Age != nil {
		data.Age = *req.Age
	}
	if req.Name != nil || req.Email != nil || req.Age != nil {
		if _, err := d.Builder().Table("users").Where("id", "=", req.Id).Update(ctx, data); err != nil {
			return api.UserUpdateRes{}, err
		}
	}
	var u models.UsersEntity
	if err := d.Builder().Table("users").Where("id", "=", req.Id).First(ctx, &u); err != nil {
		return api.UserUpdateRes{}, err
	}
	return api.UserUpdateRes{User: userItem(u)}, nil
}

// UserDelete 删除用户：影响行数为 0 时返回 404。
func UserDelete(ctx context.Context, req api.UserDeleteReq) (api.UserDeleteRes, error) {
	affected, err := dao.Default().Builder().Table("users").Where("id", "=", req.Id).Delete(ctx)
	if err != nil {
		return api.UserDeleteRes{}, err
	}
	if affected == 0 {
		w, _ := zchttp.ResponseWriterFromContext(ctx)
		writeJSON(w, http.StatusNotFound, http.StatusNotFound, "user not found")
		return api.UserDeleteRes{}, nil
	}
	return api.UserDeleteRes{Id: req.Id}, nil
}
