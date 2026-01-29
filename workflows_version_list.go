package coze

import (
	"context"
	"net/http"
)

// ListVersions lists all versions of a workflow
// You can use this API to query all historical version records of a workflow, including version number, version description, operator, and publication time.
func (r *workflows) ListVersions(ctx context.Context, req *ListWorkflowVersionsReq) (LastIDPaged[WorkflowVersionInfo], error) {
	if req.PageSize == 0 {
		req.PageSize = 10
	}
	if req.PageSize > 30 {
		req.PageSize = 30
	}
	return NewLastIDPaged(
		func(request *pageRequest) (*pageResponse[WorkflowVersionInfo], error) {
			resp := new(listWorkflowVersionsResp)
			err := r.core.rawRequest(ctx, &RawRequestReq{
				Method: http.MethodGet,
				URL:    "/v1/workflows/:workflow_id/versions",
				Body:   req.toReq(request),
			}, resp)
			if err != nil {
				return nil, err
			}
			return &pageResponse[WorkflowVersionInfo]{
				response: resp.HTTPResponse,
				HasMore:  resp.Data.HasMore,
				Data:     resp.Data.Items,
				NextID:   resp.Data.NextPageToken,
				LogID:    resp.HTTPResponse.LogID(),
			}, nil
		}, req.PageSize, req.PageToken)
}

// ListWorkflowVersionsReq represents the request parameters for listing workflow versions
type ListWorkflowVersionsReq struct {
	// WorkflowID is the ID of the workflow to query
	WorkflowID string `path:"workflow_id" json:"-"`

	// PublishStatus is the publish status of the workflow, used to filter versions with different publish statuses
	// all: all statuses
	// published_online: (default) published online version
	// unpublished_draft: draft status
	PublishStatus *PublishStatus `query:"publish_status" json:"-"`

	// PageSize sets the number of data items returned per page when paginating query results. Valid range is 1 ~ 30, default is 10
	PageSize int `query:"page_size" json:"-"`

	// PageToken is the pagination token for the next page, indicating the starting position of the next page. Default is "", meaning starting from the first page
	PageToken *string `query:"page_token" json:"-"`

	// IncludeInputOutput indicates whether to return input and output parameter structures in the response
	// true: return input and output parameter structures
	// false: do not return input and output parameter structures
	// default value is false
	IncludeInputOutput *bool `query:"include_input_output" json:"-"`
}

// WorkflowVersionInfo represents workflow version information
type WorkflowVersionInfo struct {
	// WorkflowID is the workflow ID
	WorkflowID string `json:"workflow_id"`

	// Version is the version number of the workflow, used to identify different versions of the workflow
	Version string `json:"version"`

	// Description is the description of the workflow
	Description string `json:"description"`

	// CreatedAt is the creation time of the workflow, represented as a Unix timestamp in seconds
	CreatedAt string `json:"created_at"`

	// UpdatedAt is the last update time of the workflow, represented as a Unix timestamp in seconds
	UpdatedAt string `json:"updated_at"`

	// Creator contains information about the workflow operator, including the operator's user UID and username
	Creator *WorkflowVersionCreator `json:"creator"`

	// Input is the input parameter structure of the workflow start node (returned when include_input_output is true)
	Input *WorkflowInput `json:"input,omitempty"`

	// Output is the output parameter structure of the workflow end node (returned when include_input_output is true)
	Output *WorkflowOutput `json:"output,omitempty"`
}

// WorkflowVersionCreator represents information about the workflow version operator
type WorkflowVersionCreator struct {
	// ID is the Coze user UID of the workflow operator
	ID string `json:"id"`

	// Name is the Coze username of the workflow operator
	Name string `json:"name"`
}

// WorkflowInput represents the input parameter structure of the workflow start node
type WorkflowInput struct {
	// Parameters is the input parameter structure of the start node
	Parameters map[string]*WorkflowParameter `json:"parameters"`
}

// WorkflowOutput represents the output parameter structure of the workflow end node
type WorkflowOutput struct {
	// TerminatePlan is the return type of the end node
	// return_variables: return variables
	// use_answer_content: return text
	TerminatePlan string `json:"terminate_plan"`

	// Content is the structure of the agent reply content when the workflow end node returns text. Only returned when terminate_plan is use_answer_content
	Content string `json:"content,omitempty"`

	// Parameters is an array of output variables from the workflow end node. Stored as key-value pairs in the format { "variable_name": { "type": "variable_type" } }
	Parameters map[string]*WorkflowParameter `json:"parameters"`
}

// WorkflowParameter represents the definition of a workflow parameter
type WorkflowParameter struct {
	// Type is the type of the parameter
	Type string `json:"type"`

	// Items defines the subtype of array elements when the parameter type is array
	Items *WorkflowParameter `json:"items,omitempty"`

	// Required indicates whether the input parameter is required
	// true: the parameter is required
	// false: the parameter is optional
	Required bool `json:"required"`

	// Properties defines sub-parameter information for object types when the parameter type is object, using key-value structure
	Properties map[string]*WorkflowParameter `json:"properties,omitempty"`

	// Description is the description of the parameter
	Description string `json:"description,omitempty"`

	// DefaultValue is the default value configured for the parameter
	DefaultValue string `json:"default_value,omitempty"`
}

// ListWorkflowVersionsResp represents the response data for listing workflow versions
type ListWorkflowVersionsResp struct {
	// Items is the list of historical versions of the workflow
	Items []*WorkflowVersionInfo `json:"items"`

	// HasMore indicates whether there is more data not returned in the current version list
	// true: there is more data not returned
	// false: all data has been returned
	HasMore bool `json:"has_more"`

	// NextPageToken is the pagination token indicating the starting position of the next page. When has_more is true, it indicates there is more data not returned, and you can use this token to get the next page of data
	NextPageToken string `json:"next_page_token"`
}

type listWorkflowVersionsResp struct {
	baseResponse
	Data *ListWorkflowVersionsResp `json:"data"`
}

func (r ListWorkflowVersionsReq) toReq(request *pageRequest) *ListWorkflowVersionsReq {
	return &ListWorkflowVersionsReq{
		WorkflowID:         r.WorkflowID,
		PublishStatus:      r.PublishStatus,
		PageSize:           request.PageSize,
		PageToken:          ptrNotZero(request.PageToken),
		IncludeInputOutput: r.IncludeInputOutput,
	}
}
