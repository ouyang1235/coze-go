package coze

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func mockWorkflowVersion(workflowID, version string) *WorkflowVersionInfo {
	return &WorkflowVersionInfo{
		WorkflowID:  workflowID,
		Version:     version,
		Description: randomString(20),
		CreatedAt:   "1700000000",
		UpdatedAt:   "1701234567",
		Creator: &WorkflowVersionCreator{
			ID:   randomString(10),
			Name: randomString(10),
		},
	}
}

func mockWorkflowVersionWithInputOutput(workflowID, version string) *WorkflowVersionInfo {
	v := mockWorkflowVersion(workflowID, version)
	v.Input = &WorkflowInput{
		Parameters: map[string]*WorkflowParameter{
			"USER_INPUT": {
				Type:     "string",
				Required: false,
			},
			"CONVERSATION_NAME": {
				Type:         "string",
				Required:     false,
				Description:  "test description",
				DefaultValue: "",
			},
		},
	}
	v.Output = &WorkflowOutput{
		TerminatePlan: "use_answer_content",
		Content:       "数量为{{obj_num}}",
		Parameters: map[string]*WorkflowParameter{
			"obj_num": {
				Type:     "number",
				Required: false,
			},
		},
	}
	return v
}

func TestWorkflowVersions(t *testing.T) {
	as := assert.New(t)
	t.Run("ListVersions", func(t *testing.T) {
		t.Run("success", func(t *testing.T) {
			workflows := newWorkflows(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
				as.Equal(http.MethodGet, req.Method)
				as.Equal("/v1/workflows/test_workflow_id/versions", req.URL.Path)
				as.Equal("10", req.URL.Query().Get("page_size"))
				return mockResponse(http.StatusOK, &listWorkflowVersionsResp{
					Data: &ListWorkflowVersionsResp{
						HasMore:       false,
						NextPageToken: "",
						Items: []*WorkflowVersionInfo{
							mockWorkflowVersion("test_workflow_id", "v1.0.0"),
							mockWorkflowVersion("test_workflow_id", "v0.9.0"),
						},
					},
				})
			})))
			resp, err := workflows.ListVersions(context.Background(), &ListWorkflowVersionsReq{
				WorkflowID: "test_workflow_id",
				PageSize:   10,
			})
			as.Nil(err)
			as.NotNil(resp)
			as.NotEmpty(resp.Response().LogID())
			as.False(resp.HasMore())

			items := resp.Items()
			as.Len(items, 2)
			as.Equal("test_workflow_id", items[0].WorkflowID)
			as.Equal("v1.0.0", items[0].Version)
			as.Equal("test_workflow_id", items[1].WorkflowID)
			as.Equal("v0.9.0", items[1].Version)
		})

		t.Run("success with pagination", func(t *testing.T) {
			callCount := 0
			workflows := newWorkflows(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
				callCount++
				as.Equal(http.MethodGet, req.Method)
				as.Equal("/v1/workflows/test_workflow_id/versions", req.URL.Path)
				as.Equal("20", req.URL.Query().Get("page_size"))
				pageToken := req.URL.Query().Get("page_token")
				if callCount == 1 {
					as.Empty(pageToken)
					return mockResponse(http.StatusOK, &listWorkflowVersionsResp{
						Data: &ListWorkflowVersionsResp{
							HasMore:       true,
							NextPageToken: "next_page_token_123",
							Items: []*WorkflowVersionInfo{
								mockWorkflowVersion("test_workflow_id", "v1.0.0"),
							},
						},
					})
				}
				as.Equal("next_page_token_123", pageToken)
				return mockResponse(http.StatusOK, &listWorkflowVersionsResp{
					Data: &ListWorkflowVersionsResp{
						HasMore:       false,
						NextPageToken: "",
						Items: []*WorkflowVersionInfo{
							mockWorkflowVersion("test_workflow_id", "v0.9.0"),
						},
					},
				})
			})))
			resp, err := workflows.ListVersions(context.Background(), &ListWorkflowVersionsReq{
				WorkflowID: "test_workflow_id",
				PageSize:   20,
			})
			as.Nil(err)
			as.NotNil(resp)
			as.True(resp.HasMore())

			items := resp.Items()
			as.Len(items, 1)
			as.Equal("v1.0.0", items[0].Version)

			// Test Next() to iterate through current page
			as.True(resp.Next())
			as.Equal("v1.0.0", resp.Current().Version)

			// Next() should fetch next page automatically when current page is exhausted
			as.True(resp.Next())
			as.Equal("v0.9.0", resp.Current().Version)
			as.False(resp.HasMore())
			as.Equal(2, callCount)
		})

		t.Run("success with publish_status filter", func(t *testing.T) {
			workflows := newWorkflows(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
				as.Equal(http.MethodGet, req.Method)
				as.Equal("/v1/workflows/test_workflow_id/versions", req.URL.Path)
				as.Equal("published_online", req.URL.Query().Get("publish_status"))
				return mockResponse(http.StatusOK, &listWorkflowVersionsResp{
					Data: &ListWorkflowVersionsResp{
						HasMore:       false,
						NextPageToken: "",
						Items: []*WorkflowVersionInfo{
							mockWorkflowVersion("test_workflow_id", "v1.0.0"),
						},
					},
				})
			})))
			status := PublishStatusPublishedOnline
			resp, err := workflows.ListVersions(context.Background(), &ListWorkflowVersionsReq{
				WorkflowID:    "test_workflow_id",
				PublishStatus: &status,
				PageSize:      10,
			})
			as.Nil(err)
			as.NotNil(resp)
			as.Len(resp.Items(), 1)
		})

		t.Run("success with include_input_output", func(t *testing.T) {
			workflows := newWorkflows(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
				as.Equal(http.MethodGet, req.Method)
				as.Equal("/v1/workflows/test_workflow_id/versions", req.URL.Path)
				as.Equal("true", req.URL.Query().Get("include_input_output"))
				return mockResponse(http.StatusOK, &listWorkflowVersionsResp{
					Data: &ListWorkflowVersionsResp{
						HasMore:       false,
						NextPageToken: "",
						Items: []*WorkflowVersionInfo{
							mockWorkflowVersionWithInputOutput("test_workflow_id", "v1.0.0"),
						},
					},
				})
			})))
			includeInputOutput := true
			resp, err := workflows.ListVersions(context.Background(), &ListWorkflowVersionsReq{
				WorkflowID:         "test_workflow_id",
				IncludeInputOutput: &includeInputOutput,
				PageSize:           10,
			})
			as.Nil(err)
			as.NotNil(resp)
			items := resp.Items()
			as.Len(items, 1)
			as.NotNil(items[0].Input)
			as.NotNil(items[0].Output)
			as.Equal("use_answer_content", items[0].Output.TerminatePlan)
			as.Equal("数量为{{obj_num}}", items[0].Output.Content)
		})

		t.Run("success with page_token", func(t *testing.T) {
			workflows := newWorkflows(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
				as.Equal(http.MethodGet, req.Method)
				as.Equal("/v1/workflows/test_workflow_id/versions", req.URL.Path)
				as.Equal("token_123", req.URL.Query().Get("page_token"))
				return mockResponse(http.StatusOK, &listWorkflowVersionsResp{
					Data: &ListWorkflowVersionsResp{
						HasMore:       false,
						NextPageToken: "",
						Items: []*WorkflowVersionInfo{
							mockWorkflowVersion("test_workflow_id", "v0.8.0"),
						},
					},
				})
			})))
			pageToken := "token_123"
			resp, err := workflows.ListVersions(context.Background(), &ListWorkflowVersionsReq{
				WorkflowID: "test_workflow_id",
				PageToken:  &pageToken,
				PageSize:   10,
			})
			as.Nil(err)
			as.NotNil(resp)
			as.Len(resp.Items(), 1)
			as.Equal("v0.8.0", resp.Items()[0].Version)
		})

		t.Run("success with default page_size", func(t *testing.T) {
			workflows := newWorkflows(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
				as.Equal(http.MethodGet, req.Method)
				as.Equal("/v1/workflows/test_workflow_id/versions", req.URL.Path)
				as.Equal("10", req.URL.Query().Get("page_size"))
				return mockResponse(http.StatusOK, &listWorkflowVersionsResp{
					Data: &ListWorkflowVersionsResp{
						HasMore:       false,
						NextPageToken: "",
						Items:         []*WorkflowVersionInfo{},
					},
				})
			})))
			resp, err := workflows.ListVersions(context.Background(), &ListWorkflowVersionsReq{
				WorkflowID: "test_workflow_id",
			})
			as.Nil(err)
			as.NotNil(resp)
		})

		t.Run("success with page_size limit", func(t *testing.T) {
			workflows := newWorkflows(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
				as.Equal(http.MethodGet, req.Method)
				as.Equal("/v1/workflows/test_workflow_id/versions", req.URL.Path)
				as.Equal("30", req.URL.Query().Get("page_size"))
				return mockResponse(http.StatusOK, &listWorkflowVersionsResp{
					Data: &ListWorkflowVersionsResp{
						HasMore:       false,
						NextPageToken: "",
						Items:         []*WorkflowVersionInfo{},
					},
				})
			})))
			resp, err := workflows.ListVersions(context.Background(), &ListWorkflowVersionsReq{
				WorkflowID: "test_workflow_id",
				PageSize:   50, // Should be limited to 30
			})
			as.Nil(err)
			as.NotNil(resp)
		})

		t.Run("error", func(t *testing.T) {
			workflows := newWorkflows(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
				return nil, errors.New("test error")
			})))
			_, err := workflows.ListVersions(context.Background(), &ListWorkflowVersionsReq{
				WorkflowID: "test_workflow_id",
			})
			as.NotNil(err)
			as.Contains(err.Error(), "test error")
		})

		t.Run("error response", func(t *testing.T) {
			workflows := newWorkflows(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
				return mockResponse(http.StatusBadRequest, &baseResponse{
					Code: 400,
					Msg:  "invalid workflow_id",
				})
			})))
			_, err := workflows.ListVersions(context.Background(), &ListWorkflowVersionsReq{
				WorkflowID: "invalid_id",
			})
			as.NotNil(err)
		})
	})
}
