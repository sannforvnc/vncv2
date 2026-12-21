package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/auth"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/auth/credentials"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/signer/v4"
)

var regionName = regexp.MustCompile(`^[a-z]{2,5}(-[a-z0-9]+){1,4}$`)
var guid = regexp.MustCompile(`(?i)^[a-f\d]{8}-[a-f\d]{4}-[a-f\d]{4}-[a-f\d]{4}-[a-f\d]{12}$`)

func readCloud(req *http.Request, out any) error {
	res, e := client.Do(req)
	if e != nil {
		return invalid
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return invalid
	}
	if e = json.NewDecoder(io.LimitReader(res.Body, 16<<20)).Decode(out); e != nil {
		return invalid
	}
	return nil
}

type amazon struct{}

func (amazon) Inventory(ctx context.Context, c config) (M, error) {
	if c.Secret == "" || c.Key == "" || !regionName.MatchString(c.Region) {
		return nil, invalid
	}
	return countEC2(ctx, client, "https://ec2."+c.Region+".amazonaws.com/", c)
}
func countEC2(ctx context.Context, h *http.Client, endpoint string, c config) (M, error) {
	params := url.Values{"Action": {"DescribeInstances"}, "Version": {"2016-11-15"}, "MaxResults": {"100"}}
	count := 0
	for range 50 {
		body := params.Encode()
		req, e := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(body))
		if e != nil {
			return nil, invalid
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=utf-8")
		creds := aws.Credentials{AccessKeyID: c.Key, SecretAccessKey: c.Secret}
		if e = v4.NewSigner().SignHTTP(ctx, creds, req, fmt.Sprintf("%x", sha256.Sum256([]byte(body))), "ec2", c.Region, time.Now()); e != nil {
			return nil, invalid
		}
		res, e := h.Do(req)
		if e != nil {
			return nil, invalid
		}
		var page struct {
			XMLName xml.Name `xml:"DescribeInstancesResponse"`
			States  []string `xml:"reservationSet>item>instancesSet>item>instanceState>name"`
			Next    string   `xml:"nextToken"`
		}
		e = xml.NewDecoder(io.LimitReader(res.Body, 16<<20)).Decode(&page)
		res.Body.Close()
		if e != nil || res.StatusCode != 200 {
			return nil, invalid
		}
		for _, state := range page.States {
			if state != "terminated" {
				count++
			}
		}
		if page.Next == "" {
			return M{"used": count, "region": c.Region}, nil
		}
		params.Set("NextToken", page.Next)
	}
	return nil, invalid
}

type alibaba struct{}

func (alibaba) Inventory(ctx context.Context, c config) (M, error) {
	if c.Secret == "" || c.Key == "" || !regionName.MatchString(c.Region) {
		return nil, invalid
	}
	ak, e := credentials.NewStaticAKCredentialsProviderBuilder().WithAccessKeyId(c.Key).WithAccessKeySecret(c.Secret).Build()
	if e != nil {
		return nil, invalid
	}
	rpc := new(requests.RpcRequest)
	rpc.InitWithApiInfo("Ecs", "2014-05-26", "DescribeInstances", "ecs", "openAPI")
	rpc.Scheme = "https"
	rpc.Method = "POST"
	rpc.Domain = "ecs." + c.Region + ".aliyuncs.com"
	rpc.QueryParams["RegionId"] = c.Region
	rpc.QueryParams["PageSize"] = "10"
	if e = auth.Sign(rpc, nil, c.Region, ak); e != nil {
		return nil, invalid
	}
	req, e := http.NewRequestWithContext(ctx, "POST", rpc.BuildUrl(), rpc.GetBodyReader())
	if e != nil {
		return nil, invalid
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var p struct{ TotalCount *int }
	if readCloud(req, &p) != nil || p.TotalCount == nil || *p.TotalCount < 0 {
		return nil, invalid
	}
	return M{"used": *p.TotalCount, "region": c.Region}, nil
}

type azure struct{}

func (azure) Inventory(ctx context.Context, c config) (M, error) {
	if !guid.MatchString(c.Tenant) || !guid.MatchString(c.Subscription) || !guid.MatchString(c.Key) || c.Secret == "" {
		return nil, invalid
	}
	form := url.Values{"client_id": {c.Key}, "client_secret": {c.Secret}, "scope": {"https://management.azure.com/.default"}, "grant_type": {"client_credentials"}}
	req, e := http.NewRequestWithContext(ctx, "POST", "https://login.microsoftonline.com/"+c.Tenant+"/oauth2/v2.0/token", strings.NewReader(form.Encode()))
	if e != nil {
		return nil, invalid
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var token struct{ Access_token string }
	if readCloud(req, &token) != nil || token.Access_token == "" {
		return nil, invalid
	}
	const host = "https://management.azure.com"
	path := "/subscriptions/" + c.Subscription + "/providers/Microsoft.Compute/virtualMachines"
	endpoint := host + path + "?api-version=2026-04-01"
	total := 0
	for range 50 {
		req, e = http.NewRequestWithContext(ctx, "GET", endpoint, nil)
		if e != nil || req.URL.Scheme != "https" || req.URL.Host != "management.azure.com" || req.URL.User != nil || !strings.EqualFold(req.URL.Path, path) {
			return nil, invalid
		}
		req.Header.Set("Authorization", "Bearer "+token.Access_token)
		var page struct {
			Value    []struct{}
			NextLink string
		}
		if readCloud(req, &page) != nil || page.Value == nil {
			return nil, invalid
		}
		total += len(page.Value)
		if page.NextLink == "" {
			return M{"used": total}, nil
		}
		endpoint = page.NextLink
	}
	return nil, invalid
}
