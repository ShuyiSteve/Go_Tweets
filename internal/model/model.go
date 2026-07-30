package model //对内传输的数据结构

import "time"

type (
	UserModel struct {
		ID        int64
		Email     string
		Username  string
		Password  string
		CreatedAt time.Time
		UpdatedAt time.Time
	}
)
