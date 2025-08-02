package agent

import (
	"context"
	"errors"
	"fmt"
	"os"

	httptransport "github.com/go-openapi/runtime/client"
	"github.com/openziti/zrok/agent/agentGrpc"
	"github.com/openziti/zrok/agent/proctree"
	"github.com/openziti/zrok/cmd/zrok/subordinate"
	"github.com/openziti/zrok/environment"
	"github.com/openziti/zrok/rest_client_zrok/metadata"
	"github.com/sirupsen/logrus"
)

func (a *Agent) ShareReserved(req *ShareReservedRequest) (*ShareReservedResponse, error) {
	root, err := environment.LoadRoot()
	if err != nil {
		return nil, err
	}

	if !root.IsEnabled() {
		return nil, errors.New("unable to load environment; did you 'zrok enable'?")
	}

	// Get share details from controller to validate
	zrok, err := root.Client()
	if err != nil {
		return nil, fmt.Errorf("error getting zrok client: %v", err)
	}
	auth := httptransport.APIKeyAuth("X-TOKEN", "header", root.Environment().AccountToken)

	// Get share details (external validation happens in controller)
	detailReq := metadata.NewGetShareDetailParams()
	detailReq.ShareToken = req.Token
	_, err = zrok.Metadata.GetShareDetail(detailReq, auth)
	if err != nil {
		return nil, fmt.Errorf("unable to retrieve reserved share: %v", err)
	}

	shrCmd := []string{os.Args[0], "share", "reserved", "--subordinate"}
	shr := &share{
		reserved: true,
		request:  req,
		sub:      subordinate.NewMessageHandler(),
		agent:    a,
	}
	shr.sub.MessageHandler = func(msg subordinate.Message) {
		logrus.Info(msg)
	}
	var bootErr error
	shr.sub.BootHandler = func(msgType string, msg subordinate.Message) {
		bootErr = shr.bootHandler(msgType, msg)
	}
	shr.sub.MalformedHandler = func(msg subordinate.Message) {
		logrus.Error(msg)
	}

	if req.OverrideEndpoint != "" {
		shrCmd = append(shrCmd, "--override-endpoint", req.OverrideEndpoint)
	}

	if req.Insecure {
		shrCmd = append(shrCmd, "--insecure")
	}
	shr.insecure = req.Insecure

	shrCmd = append(shrCmd, req.Token)
	shr.token = req.Token

	shr.process, err = proctree.StartChild(shr.sub.Tail, shrCmd...)
	if err != nil {
		return nil, err
	}

	<-shr.sub.BootComplete

	if bootErr == nil {
		go shr.monitor()
		a.addShare <- shr
		return &ShareReservedResponse{
			Token:             shr.token,
			BackendMode:       string(shr.backendMode),
			ShareMode:         string(shr.shareMode),
			FrontendEndpoints: shr.frontendEndpoints,
			Target:            shr.target,
		}, nil

	} else {
		if err := proctree.WaitChild(shr.process); err != nil {
			logrus.Errorf("error joining: %v", err)
		}
		return nil, fmt.Errorf("unable to start share: %v", bootErr)
	}
}

func (i *agentGrpcImpl) ShareReserved(_ context.Context, req *agentGrpc.ShareReservedRequest) (*agentGrpc.ShareReservedResponse, error) {
	if resp, err := i.agent.ShareReserved(&ShareReservedRequest{
		Token:            req.Token,
		OverrideEndpoint: req.OverrideEndpoint,
		Insecure:         req.Insecure,
	}); err == nil {
		return &agentGrpc.ShareReservedResponse{
			Token:             resp.Token,
			BackendMode:       resp.BackendMode,
			ShareMode:         resp.ShareMode,
			FrontendEndpoints: resp.FrontendEndpoints,
			Target:            resp.Target,
		}, nil
	} else {
		return nil, err
	}
}
