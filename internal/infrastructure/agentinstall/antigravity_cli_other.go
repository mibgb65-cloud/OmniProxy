//go:build !windows

package agentinstall

import catalog "omniproxy/internal/core/modelcatalog"

func AntigravityCLIPath() (string, error) { return "", ErrAGYMissing }

func LaunchAntigravityCLI(string, int, []byte, []catalog.Entry) error { return ErrAGYLaunch }
