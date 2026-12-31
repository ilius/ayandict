package template

type godebugSetting struct{}

func (godebugSetting) Value() string {
	return "1"
}

func (godebugSetting) IncNonDefault() {}

func newGodebugSetting(string) godebugSetting {
	return godebugSetting{}
}
