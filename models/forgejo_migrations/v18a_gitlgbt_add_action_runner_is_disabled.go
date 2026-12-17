// Copyright 2026 The Gitea Authors. All rights reserved.
// Copyright 2026 The Gitlgbt Authors
// Copyright 2026 Fryrvo
// SPDX-License-Identifier: MIT

package forgejo_migrations

import (
	"code.forgejo.org/xorm/xorm"
)

func init() {
	registerMigration(&Migration{
		Description: "add is_disabled column to action_runner table",
		Upgrade:     addDisabledToActionRunner,
	})
}

func addDisabledToActionRunner(x *xorm.Engine) error {
	type ActionRunner struct {
		IsDisabled bool `xorm:"is_disabled NOT NULL DEFAULT false"`
	}

	_, err := x.SyncWithOptions(xorm.SyncOptions{
		IgnoreDropIndices: true,
	}, new(ActionRunner))
	return err
}
