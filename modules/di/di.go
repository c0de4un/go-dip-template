package di

type AppDI struct {
}

var (
	_ DI = (*AppDI)(nil)
)

func NewDI() (DI, error) {
	instance := &AppDI{}

	return instance, nil
}

func (d *AppDI) Init() error {
	return nil
}

func (d *AppDI) Terminate() error {
	return nil
}
