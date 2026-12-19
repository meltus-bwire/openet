package api

import (
	"github.com/meltus-bwire/openet/internal/brand/internal/domain"
	"github.com/meltus-bwire/openet/internal/brand/internal/infrastructure"
)

type Brand = domain.Brand

var LoadOffice = infrastructure.LoadOffice

type OfficeBrand = domain.OfficeBrand

var SaveOffice = infrastructure.SaveOffice
