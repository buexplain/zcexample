package models

import "time"

// UsersEntity runtime/example.db.users 表，entity结构体，常用于数据库读取操作。
//
// 索引:
//   - PRIMARY KEY (id)
type UsersEntity struct {
	ID        int        `json:"id" db:"id" primary_key:"true" ddl:"INTEGER NOT NULL"`
	Name      string     `json:"name" db:"name" ddl:"VARCHAR(50) NOT NULL DEFAULT ''"`
	Email     string     `json:"email" db:"email" ddl:"VARCHAR(100) NOT NULL DEFAULT ''"`
	Age       int        `json:"age" db:"age" ddl:"INT NOT NULL DEFAULT 0"`
	CreatedAt *time.Time `json:"createdAt" db:"created_at" ddl:"DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP"`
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
	if e.CreatedAt != nil {
		d.CreatedAt = *e.CreatedAt
	} else {
		d.CreatedAt = nil
	}
	return d
}

// UsersDO runtime/example.db.users 表，do结构体，常用于数据库写入操作。
//
// 索引:
//   - PRIMARY KEY (id)
type UsersDO struct {
	ID        any `json:"id" db:"id" primary_key:"true" ddl:"INTEGER NOT NULL"`
	Name      any `json:"name" db:"name" ddl:"VARCHAR(50) NOT NULL DEFAULT ''"`
	Email     any `json:"email" db:"email" ddl:"VARCHAR(100) NOT NULL DEFAULT ''"`
	Age       any `json:"age" db:"age" ddl:"INT NOT NULL DEFAULT 0"`
	CreatedAt any `json:"createdAt" db:"created_at" ddl:"DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP"`
}
