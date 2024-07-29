# hyper - MatahariMart API

[![Build status](https://ci.mataharimall.com/badge?job=Build_HyperAPI_Master&label=master)](https://ci.mataharimall.com/job/Build_HyperAPI_Master)

API specification can be found at [apiary](http://docs.hypermataharimallmobileappsapi.apiary.io/)

## Installation

1. Install Golang 1.11 (ref: [https://golang.org/doc/install](https://golang.org/doc/install))
2. Clone repository `git clone git@github.com:mataharimall/hyper.git somewhere`
3. copy and adjust configuration `cp config.yaml.dist config.yaml` or you can store it anywhere else

## Running
1. Build and running `go build` from project directory
2. Running REST server  `./hyperapi` which will pick default `config.yaml` from current executable directory

for staging url, pls use: http://apihyper.mataharimall.net

## hyper-cli
hyper-cli is console based interface to run several process such nsq-listener or administrative activity.

### Installation
sh-3.2# pwd
/usr/local/go/src/github.com/mataharimall/hyperapi
sh-3.2# go install service/console/hyper-cli.go

### running nsq-listener as a service
$ hyper-cli nsq
