# gopenstick-ui

A simple Web UI for controlling the wifi on an [OpenStick](https://github.com/Basistiy/openstick-installer) Debian 13 install. Not associated with that project, just tried to show it to some children cosplaying as adults that refuse to touch the command line. 

Written by a novice gopher and a lot of go blog and stack overflow references. The HTML part took a lot of talking to a chatbot. Everything seems to work, probably missing a lot of testing and QoL features. Good luck.

# Requirements
- Go 1.26.1 - because I don't really know what I used that's not supported by earlier versions
- Default user account on OpenStick

# Build
```bash
git clone https://github.com/engirugger42/gopenstick-ui && cd gopenstick-ui
go build
```

# Run it
`./gopenstick-ui`

# Run it as a service
From the repo directory
```bash
sudo cp gopenstick.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now gopenstick
```