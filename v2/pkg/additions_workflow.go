package pkg

import (
	"strings"
	"sync"
)

// Workflows are not cached: LoadWorkFlow reads the resource bytes on every call
// and builds a fresh map. The instance layer therefore only has to be appended
// to the parsed list; the defaults and the name/tag indexing then treat an
// instance workflow like a built-in one. Same names widen the list, as upstream
// does for two built-ins with the same name, and removing an instance entry
// leaves the built-in of that name in place.
//
// The identity is the lower-cased name (`Choice` lowercases too); tags are
// indexed exactly as LoadWorkFlow indexes them.

type workflowLayer struct {
	sync.RWMutex
	instance []*Workflow
}

var workflowInstances = &workflowLayer{}

func cloneWorkflows(workflows []*Workflow) []*Workflow {
	out := make([]*Workflow, 0, len(workflows))
	for _, workflow := range workflows {
		if workflow == nil {
			continue
		}
		copied := *workflow
		copied.IPlist = append([]string(nil), workflow.IPlist...)
		copied.Tags = append([]string(nil), workflow.Tags...)
		out = append(out, &copied)
	}
	return out
}

func workflowName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// appendInstanceWorkflows adds the instance layer to a freshly parsed built-in
// list. LoadWorkFlow calls it before the defaults are filled in.
func appendInstanceWorkflows(builtin []*Workflow) []*Workflow {
	workflowInstances.RLock()
	defer workflowInstances.RUnlock()
	return append(builtin, cloneWorkflows(workflowInstances.instance)...)
}

// SetInstanceWorkflows replaces the whole instance workflow layer.
func SetInstanceWorkflows(workflows []*Workflow) {
	workflowInstances.Lock()
	defer workflowInstances.Unlock()
	workflowInstances.instance = cloneWorkflows(workflows)
}

// AddInstanceWorkflow appends one workflow to the instance layer. A name that
// also exists as a built-in keeps both, like two built-ins of the same name.
func AddInstanceWorkflow(workflow *Workflow) {
	if workflow == nil || workflowName(workflow.Name) == "" {
		return
	}
	workflowInstances.Lock()
	defer workflowInstances.Unlock()
	workflowInstances.instance = append(workflowInstances.instance, cloneWorkflows([]*Workflow{workflow})[0])
}

// RemoveInstanceWorkflows drops the instance workflows with the given name.
// A built-in of the same name stays.
func RemoveInstanceWorkflows(name string) {
	name = workflowName(name)
	if name == "" {
		return
	}
	workflowInstances.Lock()
	defer workflowInstances.Unlock()
	kept := workflowInstances.instance[:0]
	for _, workflow := range workflowInstances.instance {
		if workflowName(workflow.Name) != name {
			kept = append(kept, workflow)
		}
	}
	workflowInstances.instance = kept
}

// InstanceWorkflows returns a copy of the instance workflow layer.
func InstanceWorkflows() []*Workflow {
	workflowInstances.RLock()
	defer workflowInstances.RUnlock()
	return cloneWorkflows(workflowInstances.instance)
}
