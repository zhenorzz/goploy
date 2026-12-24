// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package api

import (
	"github.com/zhenorzz/goploy/internal/model"
	"github.com/zhenorzz/goploy/internal/server"
)

type API struct{}

func CheckProjectAccess(gp *server.Goploy, projectID int64, allPermIDs ...int64) (model.Project, error) {
	for _, permID := range allPermIDs {
		if _, ok := gp.Namespace.PermissionIDs[permID]; ok {
			return model.Project{ID: projectID, NamespaceID: gp.Namespace.ID}.GetNamespaceData()
		}
	}
	return model.Project{ID: projectID, NamespaceID: gp.Namespace.ID, UserID: gp.UserInfo.ID}.GetUserProjectData()
}
