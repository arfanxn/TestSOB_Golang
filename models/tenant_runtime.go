package models

type Control struct {
	Stop    chan struct{}
	Workers int32
}

type TenantRuntime struct {
	ID      string
	Control *Control
	Stopped chan struct{}
}
