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

	participantId, ok := activityContext.Value("cfm.participant.id")
	if ok {
		h.Monitor.Infof("Oh boy, we're replacing the user registration for participant '%s' on orchestration OID %s", participantId, activityContext.OID())
	}
	return api.ActivityResult{Result: api.ActivityResultComplete}
}

func (h AlternativeRegistrationProcessor) ProcessDispose(activityContext api.ActivityContext) api.ActivityResult {
	//TODO implement me
	return api.ActivityResult{Result: api.ActivityResultComplete}
}
