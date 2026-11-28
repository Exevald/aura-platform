package workflow

import (
	"go.temporal.io/sdk/workflow"

	workflowapi "publication/api/workflow"
)

type unpublish struct {
	*workflowapi.UnpublishWorkflowInput
}

func (*Workflows) Unpublish(
	_ workflow.Context,
	input *workflowapi.UnpublishWorkflowInput,
) (workflowapi.UnpublishWorkflow, error) {
	return &unpublish{input}, nil
}

func (w *unpublish) Execute(ctx workflow.Context) (*workflowapi.UnpublishResponse, error) {
	id := &workflowapi.ReleaseID{Id: w.Req.Id}
	if _, err := workflowapi.Close(ctx, id); err != nil {
		return nil, err
	}
	if _, err := workflowapi.DeleteShortLink(ctx, id); err != nil {
		return nil, err
	}
	if _, err := workflowapi.DeleteSnapshot(ctx, id); err != nil {
		return nil, err
	}
	return &workflowapi.UnpublishResponse{Id: id.Id}, nil
}
