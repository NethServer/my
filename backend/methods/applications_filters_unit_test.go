/*
Copyright (C) 2026 Nethesis S.r.l.
SPDX-License-Identifier: AGPL-3.0-or-later
*/

package methods

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestApplicationListFilters(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name               string
		query              string
		ok                 bool
		wantCertifications []string
		wantUserDomains    []string
	}{
		{"none: the server defaults", "", true, nil, nil},
		{"repeated values", "?certification=certified&certification=uncertified&user_domain=bound&user_domain=unbound", true,
			[]string{"certified", "uncertified"}, []string{"bound", "unbound"}},
		{"every level", "?certification=all", true, []string{"all"}, nil},
		{"unknown certification", "?certification=level5", false, nil, nil},
		{"empty certification", "?certification=", false, nil, nil},
		{"unknown user domain", "?user_domain=yes", false, nil, nil},
		{"empty user domain", "?certification=all&user_domain=", false, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/applications"+tt.query, nil)

			certifications, userDomains, ok := applicationListFilters(c)

			assert.Equal(t, tt.ok, ok)
			if !tt.ok {
				assert.Equal(t, http.StatusBadRequest, w.Code)
				return
			}
			assert.Equal(t, tt.wantCertifications, certifications)
			assert.Equal(t, tt.wantUserDomains, userDomains)
		})
	}
}
