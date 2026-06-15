SSH_KEY ?= $(HOME)/.ssh/household_key

.PHONY: git-push
git-push:
	ssh-agent bash -c 'ssh-add $(SSH_KEY); git push'