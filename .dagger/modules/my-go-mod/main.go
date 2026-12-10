package my_go_mod

import (
	"context"

	"dagger.io/dagger/core"

	"dagger/my-go-mod/internal/dagger/clients/greetings"
)

type MyGoMod struct {
	// Image the build runs on.
	BaseImageAddress string

	// +private
	Source *core.Directory
}

func New(
	ws *core.Workspace,
	// +default="alpine:3.21"
	baseImageAddress string,
) *MyGoMod {
	return &MyGoMod{
		BaseImageAddress: baseImageAddress,
		Source: ws.Directory("/", core.WorkspaceDirectoryOpts{
			Exclude: []string{"**/.git", "**/.dagger", "**/vendor"},
		}),
	}
}

// A container with the source mounted, ready to build on.
func (m *MyGoMod) Container() *core.Container {
	return core.NewContainer().
		From(m.BaseImageAddress).
		WithDirectory("/src", m.Source).
		WithWorkdir("/src")
}

func (m *MyGoMod) SayHello(ctx context.Context, name string) (string, error) {
	msg, err := greetings.New().Hello(ctx, name)
	if err != nil {
		return "", err
	}

	return m.
		Container().
		WithExec([]string{"echo", msg}).
		CombinedOutput(ctx)
}
