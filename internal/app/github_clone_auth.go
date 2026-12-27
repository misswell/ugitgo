package app

import (
	"context"
	"errors"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/forge"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo"
)

// Resolve the exact selection while the form is open. The worker must never
// consult a later picker selection, a default account or the current UI language.
func (a *app) gitHubCloneAuth(source hostingSource, item forge.HostedRepository, useSSH bool) (func(context.Context, *repository.CloneOptions) error, error) {
	target := item.HTTPS
	if useSSH {
		target = item.SSH
	}
	if !repository.GitHubCloneTarget(item.FullName, target, useSSH) {
		return nil, errors.New(tr(repository.ErrGitHubCloneTarget.Error()))
	}
	if useSSH || !item.Private {
		return nil, nil
	}

	selected, ok := a.professionalGitHubSource(source.key)
	if !ok || selected.account.ID != source.account.ID || source.account.Provider != hostingProviderGitHub ||
		source.account.URL != "https://github.com" || selected.account.URL != source.account.URL ||
		(source.key != "cli/github" && (!validHostingProfileID(source.key) || source.key != source.account.ID)) {
		return nil, errors.New(tr("The selected GitHub account is no longer available."))
	}

	var read func() (string, error)
	if source.key != "cli/github" {
		// Snapshot the same keychain and session overlay as sshSecrets().Get.
		// A missing profile must not select a host-wide legacy or CLI identity.
		ref := string(hostingSecretRef(selected.account))
		keychain := a.sshKeychain()
		mu, secrets := a.sshSessionSecretState()
		read = func() (string, error) {
			mu.RLock()
			token, present := (*secrets)[ref]
			mu.RUnlock()
			if !present {
				data, err := keychain.Get(ref)
				if err != nil && !errors.Is(err, mygo.ErrSecretNotFound) {
					return "", errors.New("Could not read saved GitHub credentials")
				}
				if err == nil {
					token = string(data)
				}
			}
			if strings.TrimSpace(token) == "" {
				return "", errors.New("No saved credentials for this GitHub account. Edit the account or choose another identity.")
			}
			return token, nil
		}
	}
	fullName := item.FullName
	return func(ctx context.Context, options *repository.CloneOptions) error {
		if options == nil || options.URL != target {
			return repository.ErrGitHubCloneTarget
		}
		return repository.PrepareGitHubClone(ctx, options, fullName, read)
	}, nil
}
