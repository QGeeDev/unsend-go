package unsend

import (
	"context"
	"fmt"
	"net/http"
)

type Domains interface {
	GetDomains(ctx context.Context) (*[]DomainDetails, error)
	CreateDomain(ctx context.Context, request CreateDomainRequest) (*DomainDetails, error)
	VerifyDomain(ctx context.Context, domainId int) (*VerifyDomainResponse, error)
}

type CreateDomainRequest struct {
	Name   string `json:"name"`
	Region string `json:"region"`
}

type DomainDetails struct {
	Id            int    `json:"id"`
	Name          string `json:"name"`
	TeamId        int    `json:"teamId"`
	Status        string `json:"status"`
	PublicKey     string `json:"publicKey"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
	Region        string `json:"region"`
	ClickTracking bool   `json:"clickTracking"`
	OpenTracking  bool   `json:"openTracking"`
	DkimStatus    string `json:"dkimStatus,omitempty"`
	SpfDetails    string `json:"spfDetails,omitempty"`
	DmarcAdded    bool   `json:"dmarcAdded,omitempty"`
	IsVerifying   bool   `json:"isVerifying,omitempty"`
	ErrorMessage  string `json:"errorMessage,omitempty"`
	Subdomain     string `json:"subdomain,omitempty"`
}

type VerifyDomainResponse struct {
	Message string `json:"message"`
}

type DomainsImpl struct {
	Client *Client
}

func (d *DomainsImpl) GetDomains(ctx context.Context) (*[]DomainDetails, error) {
	path := "api/v1/domains"

	req, err := d.Client.NewRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	response := new([]DomainDetails)
	err = d.Client.Execute(req, response)
	if err != nil {
		return nil, err
	}

	return response, nil
}

func (d *DomainsImpl) CreateDomain(ctx context.Context, request CreateDomainRequest) (*DomainDetails, error) {
	path := "api/v1/domains"

	if err := request.Validate(); err != nil {
		return nil, fmt.Errorf("[ERROR]: CreateDomainRequest not valid; %v", err.Errors)
	}

	req, err := d.Client.NewRequest(http.MethodPost, path, request)
	if err != nil {
		return nil, err
	}

	response := new(DomainDetails)
	err = d.Client.Execute(req, response)
	if err != nil {
		return nil, err
	}

	return response, nil
}

func (d *DomainsImpl) VerifyDomain(ctx context.Context, domainId int) (*VerifyDomainResponse, error) {
	path := fmt.Sprintf("api/v1/domains/%v/verify", domainId)

	req, err := d.Client.NewRequest(http.MethodPut, path, nil)
	if err != nil {
		return nil, err
	}

	response := new(VerifyDomainResponse)
	err = d.Client.Execute(req, response)
	if err != nil {
		return nil, err
	}

	return response, nil
}
