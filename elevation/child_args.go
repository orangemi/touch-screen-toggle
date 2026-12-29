package elevation

import "strings"

const (
	touchscreenActionArgPrefix = "--touchscreen-action="
	instanceIDArgPrefix        = "--touchscreen-instance-id="
)

type childRequest struct {
	enable     bool
	instanceID string
}

func parseChildArgs(args []string) (childRequest, bool) {
	var action string
	var instanceID string
	var actionSet bool
	var instanceIDSet bool
	for _, arg := range args {
		switch {
		case strings.HasPrefix(arg, touchscreenActionArgPrefix):
			if actionSet {
				return childRequest{}, false
			}
			action = strings.TrimPrefix(arg, touchscreenActionArgPrefix)
			actionSet = true
		case strings.HasPrefix(arg, instanceIDArgPrefix):
			if instanceIDSet {
				return childRequest{}, false
			}
			instanceID = strings.TrimPrefix(arg, instanceIDArgPrefix)
			instanceIDSet = true
		default:
			return childRequest{}, false
		}
	}

	switch action {
	case "enable":
		return childRequest{enable: true, instanceID: instanceID}, true
	case "disable":
		return childRequest{enable: false, instanceID: instanceID}, true
	default:
		return childRequest{}, false
	}
}
