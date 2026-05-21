package rms

import "github.com/free5gc/util/fsm"

type CustomizedRMS struct {
	// implement your customized RMS fields here
}

// Subscription model for RMM
type Subscription struct {
	SubId     string `json:"subId"`
	UeId      string `json:"ueId"`
	NotifyUri string `json:"notifyUri"`
}

// Notification payload
type UeRMNotif struct {
	SubId     string `json:"subId"`
	UeId      string `json:"ueId"`
	PrevState string `json:"from"`
	CurrState string `json:"to"`
}

func NewRMS(
// implement your customized RMS initialization here
) fsm.RMS {
	return &CustomizedRMS{}
}

func (rms *CustomizedRMS) HandleEvent(state *fsm.State, event fsm.EventType, args fsm.ArgsType, trans fsm.Transition) {
	// implement your customized RMS logic here
}
