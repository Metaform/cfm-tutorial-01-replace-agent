package activity

import (
	"net/http"

	"github.com/eclipse-cfm/cfm/common/system"
	"github.com/eclipse-cfm/cfm/pmanager/api"
)

type AlternativeRegistrationProcessor struct {
	api.BaseActivityProcessor
	Monitor system.LogMonitor
	// those are not exported:
	httpClient http.Client
}

func NewProcessor(monitor system.LogMonitor, client http.Client) AlternativeRegistrationProcessor {
	return AlternativeRegistrationProcessor{
		BaseActivityProcessor: api.BaseActivityProcessor{},
		Monitor:               monitor,
		httpClient:            client,
	}
}

func (h AlternativeRegistrationProcessor) ProcessDeploy(activityContext api.ActivityContext) api.ActivityResult {

	h.Monitor.Infof("Processing deployment for alternative registration for OID %s", activityContext.OID())

	return api.ActivityResult{Result: api.ActivityResultComplete}
}

func (h AlternativeRegistrationProcessor) ProcessDispose(activityContext api.ActivityContext) api.ActivityResult {
	//TODO implement me
	return api.ActivityResult{Result: api.ActivityResultComplete}
}
