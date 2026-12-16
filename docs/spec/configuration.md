# Configuration

- on repo checkout there's a .config file template (e.g. .config.template) with some sane defaults
- the user has to copy the file (e.g. .config.template -> .config) on first checkout so their changes are not discarded
- the .config file is gitignored
- configuration changes done-in app are saved to the config file
- configuration changes done in the config file are reflected in-app on next app start

## Polling

- the polling is configurable
- the repos which should be polled are also configured in the config file

## Sane default config

- no repos
- polling every minute
