package app

import (
	desc "github.com/fidesy-pay/alerts-service/pkg/alerts-service"
	"google.golang.org/grpc"
)

type (
	Implementation struct {
		desc.UnimplementedAlertsServiceServer
	}
)

func New() *Implementation {
	return &Implementation{}
}

func (i *Implementation) GetDescription() *grpc.ServiceDesc {
	return &desc.AlertsService_ServiceDesc
}
