# gopenstick-ui

A simple Web UI for controlling the wifi on an [OpenStick](https://github.com/Basistiy/openstick-installer) Debian 13 install. Not associated with that project, just tried to show it to some children cosplaying as adults that refuse to touch the command line. 

Written by a novice gopher and a lot of go blog and stack overflow references. The HTML part took a lot of talking to a chatbot. Everything seems to work, probably missing a lot of testing and QoL features. Good luck.

# Design
It's a very simple program, but there are a couple design desicions I think worth mentioning.

1. Every action is a GET or POST request and it refreshes the page. Cortex-A53 is pretty underpowered, especially if you don't disable the modem or have other applications running. So, no Javascript or SPAs or frameworks here. Also, I don't like coding in those, so I don't do it.
2. Every action has its own handler, but every page gets run through a `makeHandler` function. At this time, there is only one page, but I'm considering making other pages and this seemed like a sound design choice. Also, I did not come up with this pattern, I pulled it straight from the Go Programming Language Documentation article [Writing Web Applications
](https://go.dev/doc/articles/wiki/). 

# Requirements
- Go 1.26.1 - because I don't really know what I used that's not supported by earlier versions
- Default user account on OpenStick

# Tested Models
UZ801 v3.31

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

# Releases
There is a demonstrative v0.0.1 release that includes a binary. Couple notes:
- I built it on my machine, not github. I don't know how that affects trust levels, but there you go.
- I ran it on a UZ801 v3.31 because that's all I have, YMMV on other models
- I haven't tested every corner case. I probably never will. Maybe if I ever feel like learning `go test`
