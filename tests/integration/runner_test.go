// Copyright 2025 The Forgejo Authors. All rights reserved.
// SPDX-License-Identifier: GPL-3.0-or-later

package integration

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	actions_model "forgejo.org/models/actions"
	repo_model "forgejo.org/models/repo"
	"forgejo.org/models/unittest"
	user_model "forgejo.org/models/user"
	"forgejo.org/modules/base"
	app_context "forgejo.org/services/context"
	"forgejo.org/tests"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunnerModification(t *testing.T) {
	defer unittest.OverrideFixtures("tests/integration/fixtures/TestRunnerModification")()
	defer tests.PrepareTestEnv(t)()

	user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})
	userRunner := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: 1001, OwnerID: user.ID})
	userURL := "/user/settings/actions/runners"
	org := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 3, Type: user_model.UserTypeOrganization})
	orgRunner := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: 1002, OwnerID: org.ID})
	orgURL := "/org/" + org.Name + "/settings/actions/runners"
	repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1, OwnerID: user.ID})
	repoRunner := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: 1003, RepoID: repo.ID})
	repoURL := "/" + repo.FullName() + "/settings/actions/runners"
	admin := unittest.AssertExistsAndLoadBean(t, &user_model.User{IsAdmin: true})
	globalRunner := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: 1004}, "owner_id = 0 AND repo_id = 0")
	adminURL := "/admin/actions/runners"

	adminSess := loginUser(t, admin.Name)
	sess := loginUser(t, user.Name)

	doDisable := func(t *testing.T, sess *TestSession, baseURL string, id int64, expectedStatus int) {
		req := NewRequest(t, "POST", fmt.Sprintf("%s/%d/update-runner?disabled=true", baseURL, id))
		sess.MakeRequest(t, req, expectedStatus)
	}

	doEnable := func(t *testing.T, sess *TestSession, baseURL string, id int64, expectedStatus int) {
		req := NewRequest(t, "POST", fmt.Sprintf("%s/%d/update-runner?disabled=false", baseURL, id))
		sess.MakeRequest(t, req, expectedStatus)
	}

	test := func(t *testing.T, fail bool, baseURL string, id int64) {
		defer tests.PrintCurrentTest(t, 1)()
		t.Helper()

		sess := sess
		if baseURL == adminURL {
			sess = adminSess
		}

		originalRunner := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: id})

		req := NewRequestWithValues(t, "POST", baseURL+fmt.Sprintf("/%d/edit", id), map[string]string{
			"runner_name":        "New Name",
			"runner_description": "New Description",
		})
		if fail {
			sess.MakeRequest(t, req, http.StatusNotFound)
		} else {
			sess.MakeRequest(t, req, http.StatusSeeOther)
			flashCookie := sess.GetCookie(app_context.CookieNameFlash)
			assert.NotNil(t, flashCookie)
			assert.Equal(t, "success%3DRunner%2Bedited%2Bsuccessfully", flashCookie.Value)

			// Verify that the runner's token isn't changed during a normal update when token regeneration is not
			// requested.
			updatedRunner := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: id})
			assert.Equal(t, originalRunner.TokenHash, updatedRunner.TokenHash, "token was changed unexpectedly")
			assert.Equal(t, originalRunner.TokenSalt, updatedRunner.TokenSalt, "token was changed unexpectedly")
		}

		if fail {
			doDisable(t, sess, baseURL, id, http.StatusNotFound)
			doEnable(t, sess, baseURL, id, http.StatusNotFound)
			assert.False(t, unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: id}).IsDisabled)
		} else {
			doDisable(t, sess, baseURL, id, http.StatusOK)
			assert.True(t, unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: id}).IsDisabled)
			doEnable(t, sess, baseURL, id, http.StatusOK)
			assert.False(t, unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: id}).IsDisabled)
		}

		req = NewRequest(t, "POST", baseURL+fmt.Sprintf("/%d/delete", id))
		if fail {
			sess.MakeRequest(t, req, http.StatusNotFound)
		} else {
			sess.MakeRequest(t, req, http.StatusOK)
			flashCookie := sess.GetCookie(app_context.CookieNameFlash)
			assert.NotNil(t, flashCookie)
			assert.Equal(t, "success%3DRunner%2Bdeleted%2Bsuccessfully", flashCookie.Value)
		}
	}

	t.Run("User runner", func(t *testing.T) {
		t.Run("Organisation", func(t *testing.T) {
			test(t, true, orgURL, userRunner.ID)
		})
		t.Run("Repository", func(t *testing.T) {
			test(t, true, repoURL, userRunner.ID)
		})
		t.Run("User", func(t *testing.T) {
			test(t, false, userURL, userRunner.ID)
		})
	})

	t.Run("Organisation runner", func(t *testing.T) {
		t.Run("Repository", func(t *testing.T) {
			test(t, true, repoURL, orgRunner.ID)
		})
		t.Run("User", func(t *testing.T) {
			test(t, true, userURL, orgRunner.ID)
		})
		t.Run("Organisation", func(t *testing.T) {
			test(t, false, orgURL, orgRunner.ID)
		})
	})

	t.Run("Repository runner", func(t *testing.T) {
		t.Run("Organisation", func(t *testing.T) {
			test(t, true, orgURL, repoRunner.ID)
		})
		t.Run("User", func(t *testing.T) {
			test(t, true, userURL, repoRunner.ID)
		})
		t.Run("Repository", func(t *testing.T) {
			test(t, false, repoURL, repoRunner.ID)
		})
	})

	t.Run("Global runner", func(t *testing.T) {
		t.Run("Organisation", func(t *testing.T) {
			test(t, true, orgURL, globalRunner.ID)
		})
		t.Run("User", func(t *testing.T) {
			test(t, true, userURL, globalRunner.ID)
		})
		t.Run("Repository", func(t *testing.T) {
			test(t, true, repoURL, globalRunner.ID)
		})
		t.Run("Admin", func(t *testing.T) {
			test(t, false, adminURL, globalRunner.ID)
		})
	})

	t.Run("BulkAction", func(t *testing.T) {
		// Create a fresh set scoped to this subtest.
		require.NoError(t, actions_model.CreateRunner(t.Context(), &actions_model.ActionRunner{Name: "bulk-runner-1", TokenHash: "e", UUID: "e"}))
		require.NoError(t, actions_model.CreateRunner(t.Context(), &actions_model.ActionRunner{Name: "bulk-runner-2", TokenHash: "f", UUID: "f"}))
		require.NoError(t, actions_model.CreateRunner(t.Context(), &actions_model.ActionRunner{Name: "bulk-runner-3", TokenHash: "g", UUID: "g"}))
		r1 := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{Name: "bulk-runner-1"})
		r2 := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{Name: "bulk-runner-2"})
		r3 := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{Name: "bulk-runner-3"})
		allIDs := []int64{r1.ID, r2.ID, r3.ID}
		bulkURL := adminURL + "/bulk"
		doBulk := func(t *testing.T, sess *TestSession, action string, ids []int64, expectedStatus int) {
			req := NewRequestWithValues(t, "POST", bulkURL, map[string]string{
				"action": action,
				"ids":    strings.Join(base.Int64sToStrings(ids), ","),
			})
			sess.MakeRequest(t, req, expectedStatus)
		}

		t.Run("NonAdminForbidden", func(t *testing.T) {
			doBulk(t, sess, "disable", allIDs, http.StatusForbidden)
			for _, id := range allIDs {
				v := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: id})
				assert.False(t, v.IsDisabled, "runner %d should not have been disabled", id)
			}
		})

		t.Run("InvalidAction", func(t *testing.T) {
			doBulk(t, adminSess, "evict", allIDs, http.StatusBadRequest)
		})

		t.Run("EmptyIDs", func(t *testing.T) {
			doBulk(t, adminSess, "delete", nil, http.StatusBadRequest)
			for _, id := range allIDs {
				unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: id})
			}
		})

		t.Run("DisableEnable", func(t *testing.T) {
			doBulk(t, adminSess, "disable", allIDs, http.StatusOK)
			for _, id := range allIDs {
				v := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: id})
				assert.True(t, v.IsDisabled, "runner %d should be disabled", id)
			}
			doBulk(t, adminSess, "enable", allIDs, http.StatusOK)
			for _, id := range allIDs {
				v := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: id})
				assert.False(t, v.IsDisabled, "runner %d should be enabled", id)
			}
		})

		t.Run("Delete", func(t *testing.T) {
			doBulk(t, adminSess, "delete", allIDs, http.StatusOK)
			for _, id := range allIDs {
				unittest.AssertNotExistsBean(t, &actions_model.ActionRunner{ID: id})
			}
		})
	})
}

func TestRunnerVisibility(t *testing.T) {
	defer unittest.OverrideFixtures("tests/integration/fixtures/TestRunnerVisibility")()
	defer tests.PrepareTestEnv(t)()

	admin := unittest.AssertExistsAndLoadBean(t, &user_model.User{IsAdmin: true})
	user2 := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})

	runnerOne := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: 719931})
	runnerTwo := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: 719932})
	runnerThree := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: 719933})
	runnerFour := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: 719934})
	runnerFive := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: 719935})
	runnerSix := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunner{ID: 719936})

	containsText := func(selection *goquery.Selection, text string) bool {
		filtered := selection.FilterFunction(func(i int, s *goquery.Selection) bool {
			return strings.Contains(strings.TrimSpace(s.Text()), text)
		})
		return filtered.Length() == 1
	}

	t.Run("runner list", func(t *testing.T) {
		testCases := []struct {
			name              string
			user              *user_model.User
			url               string
			expectedRunners   []*actions_model.ActionRunner
			unexpectedRunners []*actions_model.ActionRunner
		}{
			{
				name:              "Admin sees all",
				user:              admin,
				url:               "/admin/actions/runners",
				expectedRunners:   []*actions_model.ActionRunner{runnerOne, runnerTwo, runnerThree, runnerFour, runnerFive, runnerSix},
				unexpectedRunners: []*actions_model.ActionRunner{},
			},
			{
				name:              "User sees own and global",
				user:              user2,
				url:               "/user/settings/actions/runners",
				expectedRunners:   []*actions_model.ActionRunner{runnerTwo, runnerFour},
				unexpectedRunners: []*actions_model.ActionRunner{runnerOne, runnerThree, runnerFive, runnerSix},
			},
			{
				name:              "Org sees own and global",
				user:              user2,
				url:               "/org/org3/settings/actions/runners",
				expectedRunners:   []*actions_model.ActionRunner{runnerOne, runnerFour},
				unexpectedRunners: []*actions_model.ActionRunner{runnerTwo, runnerThree, runnerFive, runnerSix},
			},
			{
				name:              "User repo sees own and user's and global",
				user:              user2,
				url:               "/user2/test_workflows/settings/actions/runners",
				expectedRunners:   []*actions_model.ActionRunner{runnerTwo, runnerFour, runnerSix},
				unexpectedRunners: []*actions_model.ActionRunner{runnerOne, runnerThree, runnerFive},
			},
		}
		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				session := loginUser(t, testCase.user.Name)

				request := NewRequest(t, "GET", testCase.url)
				response := session.MakeRequest(t, request, http.StatusOK)

				htmlDoc := NewHTMLParser(t, response.Body)
				for _, expectedRunner := range testCase.expectedRunners {
					selector := fmt.Sprintf("td:contains('%s')", expectedRunner.Name)
					assert.Equal(t, 1, htmlDoc.Find(selector).Length(), "runner '%s' could not be found", expectedRunner.Name)
				}
				for _, unexpectedRunner := range testCase.unexpectedRunners {
					selector := fmt.Sprintf("td:contains('%s')", unexpectedRunner.Name)
					assert.Zero(t, htmlDoc.Find(selector).Length(), "runner '%s' is unexpectedly present", unexpectedRunner.Name)
				}
			})
		}
	})

	t.Run("runner details", func(t *testing.T) {
		testCases := []struct {
			name             string
			user             *user_model.User
			runner           *actions_model.ActionRunner
			accessibleURLs   []string
			inaccessibleURLs []string
		}{
			{
				name:   "Organization runner",
				user:   user2,
				runner: runnerOne,
				// Actions are disabled on all repositories of org3. That's why runnerOne isn't accessible in any
				// repository.
				accessibleURLs:   []string{"/org/org3/settings/actions/runners"},
				inaccessibleURLs: []string{"/user/settings/actions/runners", "/user2/test_workflows/settings/actions/runners"},
			},
			{
				name:             "User runner",
				user:             user2,
				runner:           runnerTwo,
				accessibleURLs:   []string{"/user/settings/actions/runners", "/user2/test_workflows/settings/actions/runners"},
				inaccessibleURLs: []string{"/org/org3/settings/actions/runners"},
			},
			{
				name:   "Global runner",
				user:   user2,
				runner: runnerFour,
				accessibleURLs: []string{
					"/user/settings/actions/runners",
					"/user2/test_workflows/settings/actions/runners",
					"/org/org3/settings/actions/runners",
				},
				inaccessibleURLs: []string{},
			},
			{
				name:             "Repository runner",
				user:             user2,
				runner:           runnerSix,
				accessibleURLs:   []string{"/user2/test_workflows/settings/actions/runners"},
				inaccessibleURLs: []string{"/user/settings/actions/runners", "/org/org3/settings/actions/runners"},
			},
		}
		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				session := loginUser(t, testCase.user.Name)

				for _, accessibleURL := range testCase.accessibleURLs {
					request := NewRequest(t, "GET", fmt.Sprintf("%s/%d", accessibleURL, testCase.runner.ID))
					response := session.MakeRequest(t, request, http.StatusOK)

					htmlDoc := NewHTMLParser(t, response.Body)
					assert.True(t, containsText(htmlDoc.Find("dd"), testCase.runner.UUID))
				}
				for _, inaccessibleURL := range testCase.inaccessibleURLs {
					request := NewRequest(t, "GET", fmt.Sprintf("%s/%d", inaccessibleURL, testCase.runner.ID))
					response := session.MakeRequest(t, request, http.StatusNotFound)

					htmlDoc := NewHTMLParser(t, response.Body)
					assert.False(t, containsText(htmlDoc.Find("body"), testCase.runner.UUID))
				}
			})
		}
	})
}
