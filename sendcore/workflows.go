package sendcore

import "encoding/json"

type WorkflowsResource struct {
	client *Client
}

func (r *WorkflowsResource) List() ([]Workflow, error) {
	b, err := r.client.do("GET", "/organizations/workflows", nil)
	if err != nil {
		return nil, err
	}
	var workflows []Workflow
	if err := json.Unmarshal(b, &workflows); err != nil {
		return nil, err
	}
	return workflows, nil
}

func (r *WorkflowsResource) Get(id string) (*Workflow, error) {
	b, err := r.client.do("GET", "/organizations/workflows/"+id, nil)
	if err != nil {
		return nil, err
	}
	var workflow Workflow
	if err := json.Unmarshal(b, &workflow); err != nil {
		return nil, err
	}
	return &workflow, nil
}

func (r *WorkflowsResource) Create(params Workflow) (*Workflow, error) {
	b, err := r.client.do("POST", "/organizations/workflows", params)
	if err != nil {
		return nil, err
	}
	var workflow Workflow
	if err := json.Unmarshal(b, &workflow); err != nil {
		return nil, err
	}
	return &workflow, nil
}

func (r *WorkflowsResource) Update(id string, params Workflow) (*Workflow, error) {
	b, err := r.client.do("PUT", "/organizations/workflows/"+id, params)
	if err != nil {
		return nil, err
	}
	var workflow Workflow
	if err := json.Unmarshal(b, &workflow); err != nil {
		return nil, err
	}
	return &workflow, nil
}

func (r *WorkflowsResource) Delete(id string) error {
	_, err := r.client.do("DELETE", "/organizations/workflows/"+id, nil)
	return err
}

func (r *WorkflowsResource) Activate(id string) (*Workflow, error) {
	b, err := r.client.do("POST", "/organizations/workflows/"+id+"/activate", nil)
	if err != nil {
		return nil, err
	}
	var workflow Workflow
	if err := json.Unmarshal(b, &workflow); err != nil {
		return nil, err
	}
	return &workflow, nil
}

func (r *WorkflowsResource) Pause(id string) (*Workflow, error) {
	b, err := r.client.do("POST", "/organizations/workflows/"+id+"/pause", nil)
	if err != nil {
		return nil, err
	}
	var workflow Workflow
	if err := json.Unmarshal(b, &workflow); err != nil {
		return nil, err
	}
	return &workflow, nil
}

func (r *WorkflowsResource) AddStep(workflowId string, params WorkflowStep) (*WorkflowStep, error) {
	b, err := r.client.do("POST", "/organizations/workflows/"+workflowId+"/steps", params)
	if err != nil {
		return nil, err
	}
	var step WorkflowStep
	if err := json.Unmarshal(b, &step); err != nil {
		return nil, err
	}
	return &step, nil
}

func (r *WorkflowsResource) UpdateStep(stepId string, params WorkflowStep) (*WorkflowStep, error) {
	b, err := r.client.do("PUT", "/organizations/workflows/steps/"+stepId, params)
	if err != nil {
		return nil, err
	}
	var step WorkflowStep
	if err := json.Unmarshal(b, &step); err != nil {
		return nil, err
	}
	return &step, nil
}

func (r *WorkflowsResource) DeleteStep(stepId string) error {
	_, err := r.client.do("DELETE", "/organizations/workflows/steps/"+stepId, nil)
	return err
}

func (r *WorkflowsResource) GetExecutions(workflowId string) ([]WorkflowExecution, error) {
	b, err := r.client.do("GET", "/organizations/workflows/"+workflowId+"/executions", nil)
	if err != nil {
		return nil, err
	}
	var executions []WorkflowExecution
	if err := json.Unmarshal(b, &executions); err != nil {
		return nil, err
	}
	return executions, nil
}

func (r *WorkflowsResource) GetExecution(executionId string) (*WorkflowExecution, error) {
	b, err := r.client.do("GET", "/organizations/workflows/executions/"+executionId, nil)
	if err != nil {
		return nil, err
	}
	var execution WorkflowExecution
	if err := json.Unmarshal(b, &execution); err != nil {
		return nil, err
	}
	return &execution, nil
}

type TestWorkflowParams struct {
	ContactId string `json:"contactId"`
}

func (r *WorkflowsResource) Test(workflowId, contactId string) (*WorkflowExecution, error) {
	params := TestWorkflowParams{ContactId: contactId}
	b, err := r.client.do("POST", "/organizations/workflows/"+workflowId+"/test", params)
	if err != nil {
		return nil, err
	}
	var execution WorkflowExecution
	if err := json.Unmarshal(b, &execution); err != nil {
		return nil, err
	}
	return &execution, nil
}
