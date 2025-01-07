package events

type EventType int32

// example event data struct
type AdyenTerminalForwardData struct {
	RequestedAmount float64
	MerchantID      string
	TerminalID      string
}

type TxnCompletedData struct {
	TxnId             string
	AcquirerReference string
	Acquirer          string
	MerchantID        string
	Amount            float64
	Currency          string
	// TODO: data model design for transaction events
}
