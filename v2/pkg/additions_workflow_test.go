package pkg

import "testing"

func workflowPorts(workflowMap WorkflowMap, name string) []string {
	var ports []string
	for _, workflow := range workflowMap.Choice(name) {
		ports = append(ports, workflow.Ports)
	}
	return ports
}

// The workflow instance layer is appended to the parsed built-ins before the
// defaults are filled in: an added workflow keeps its ports, gets the defaults
// and widens the list when a second entry has the same name; removal takes the
// instance entries out and the whole layer can be replaced.
func TestInstanceWorkflowLayer(t *testing.T) {
	AddInstanceWorkflow(&Workflow{Name: "brick-workflow", Ports: "31337"})
	t.Cleanup(func() { RemoveInstanceWorkflows("brick-workflow") })

	workflowMap, err := LoadWorkFlow()
	if err != nil {
		t.Fatalf("LoadWorkFlow: %v", err)
	}
	got := workflowMap.Choice("brick-workflow")
	if len(got) != 1 || got[0].Ports != "31337" {
		t.Fatalf("the added workflow = %v", got)
	}
	if got[0].Mod == "" || got[0].IpProbe == "" || got[0].Exploit == "" {
		t.Fatalf("the added workflow did not get the defaults: %+v", got[0])
	}

	// Same-name juxtaposition, as upstream does for two built-ins of one name.
	AddInstanceWorkflow(&Workflow{Name: "brick-workflow", Ports: "31338"})
	workflowMap, err = LoadWorkFlow()
	if err != nil {
		t.Fatalf("LoadWorkFlow: %v", err)
	}
	if got := workflowPorts(workflowMap, "brick-workflow"); len(got) != 2 {
		t.Fatalf("the same-name workflows = %v, want both", got)
	}

	RemoveInstanceWorkflows("brick-workflow")
	workflowMap, err = LoadWorkFlow()
	if err != nil {
		t.Fatalf("LoadWorkFlow: %v", err)
	}
	if got := workflowMap.Choice("brick-workflow"); len(got) != 0 {
		t.Fatalf("the removed workflow is still chosen: %v", got)
	}

	SetInstanceWorkflows([]*Workflow{{Name: "brick-whole", Ports: "31339"}})
	workflowMap, err = LoadWorkFlow()
	if err != nil {
		t.Fatalf("LoadWorkFlow: %v", err)
	}
	if got := workflowMap.Choice("brick-whole"); len(got) != 1 || got[0].Ports != "31339" {
		t.Fatalf("the replaced layer workflow = %v", got)
	}
	if got := InstanceWorkflows(); len(got) != 1 || got[0].Name != "brick-whole" {
		t.Fatalf("InstanceWorkflows = %v", got)
	}
	SetInstanceWorkflows(nil)
}
