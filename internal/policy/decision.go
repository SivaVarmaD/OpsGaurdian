package policy

type Decision struct {
	Allowed         bool
	RequireApproval bool
	Reason          string
}