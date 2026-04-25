package app

import "github.com/c0de4un/go-dip-template/modules/di"

type impl struct {
	diContainer di.DI
}

var (
	_ App = (*impl)(nil)
)

func New() (App, error) {
	container, err := di.NewDI()
	if err != nil {
		return nil, err
	}

	instance := &impl{
		diContainer: container,
	}

	err = container.Init()
	if err != nil {
		return nil, err
	}

	return instance, nil
}

func (a *impl) Run() error {
	return nil
}
