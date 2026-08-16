package models

import "time"

// UsersEntity runtime/example.db.users 表，entity结构体，常用于数据库读取操作。
type UsersEntity struct {
	ID        int       `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Email     string    `json:"email" db:"email"`
	Age       int       `json:"age" db:"age"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
}

func (e *UsersEntity) ToDO(usersDO ...*UsersDO) *UsersDO {
	var d *UsersDO
	if len(usersDO) > 0 && usersDO[0] != nil {
		d = usersDO[0]
	} else {
		d = &UsersDO{}
	}
	d.ID = e.ID
	d.Name = e.Name
	d.Email = e.Email
	d.Age = e.Age
	d.CreatedAt = e.CreatedAt
	return d
}

// UsersDO runtime/example.db.users 表，do结构体，常用于数据库写入操作。
type UsersDO struct {
	ID        any `json:"id" db:"id"`
	Name      any `json:"name" db:"name"`
	Email     any `json:"email" db:"email"`
	Age       any `json:"age" db:"age"`
	CreatedAt any `json:"createdAt" db:"created_at"`
}

func (d *UsersDO) ToEntity(usersEntity ...*UsersEntity) *UsersEntity {
	var e *UsersEntity
	if len(usersEntity) > 0 && usersEntity[0] != nil {
		e = usersEntity[0]
	} else {
		e = &UsersEntity{}
	}
	if v, ok := d.ID.(int); ok {
		e.ID = v
	}
	if v, ok := d.Name.(string); ok {
		e.Name = v
	}
	if v, ok := d.Email.(string); ok {
		e.Email = v
	}
	if v, ok := d.Age.(int); ok {
		e.Age = v
	}
	if v, ok := d.CreatedAt.(time.Time); ok {
		e.CreatedAt = v
	}
	return e
}
