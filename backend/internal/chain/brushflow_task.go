// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

import "github.com/hxpt/ptpatronus/internal/db/models"

// 刷流任务的编辑写入。brushflow.go 已到行数棘轮上限，任务写入单独放这里。

// UpdateTaskCols 按列更新任务（HTTP 面的编辑用，见 oper.UpdateTaskCols）：
// 只写 present 列出的字段，其余保持库里的值。
func (c *BrushFlowChain) UpdateTaskCols(
	id uint, t *models.BrushFlowTask, present []string,
) error {
	return c.op.UpdateTaskCols(id, t, present)
}
