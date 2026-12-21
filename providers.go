package main

import "context"

// An absent field means unavailable, never zero remaining or unlimited.
var adapters = map[string]provider{
	"AWS": amazon{}, "Alibaba Cloud": alibaba{}, "Microsoft Azure": azure{},
	"DigitalOcean": ocean{}, "Civo": civo{}, "Linode": linode{}, "Vultr": vultr{}, "UpCloud": upcloud{},
}

type civo struct{}

func (civo) Inventory(ctx context.Context, c config) (M, error) {
	key := c.Key
	var q map[string]int64
	// Quota responses also contain personal account details. Decode numeric
	// fields explicitly; never retain or forward the source response.
	var data struct {
		Count    *int64 `json:"instance_count_limit"`
		Used     *int64 `json:"instance_count_usage"`
		CPU      *int64 `json:"cpu_core_limit"`
		CPUUsed  *int64 `json:"cpu_core_usage"`
		RAM      *int64 `json:"ram_mb_limit"`
		RAMUsed  *int64 `json:"ram_mb_usage"`
		Disk     *int64 `json:"disk_gb_limit"`
		DiskUsed *int64 `json:"disk_gb_usage"`
	}
	if e := request(ctx, "https://api.civo.com/v2/quota", key, "", nil, &data); e != nil {
		return nil, e
	}
	if data.Count == nil || data.Used == nil || *data.Count < 0 || *data.Used < 0 {
		return nil, invalid
	}
	q = map[string]int64{}
	for name, pair := range map[string][2]*int64{"cpu": {data.CPU, data.CPUUsed}, "ram_mb": {data.RAM, data.RAMUsed}, "disk_gb": {data.Disk, data.DiskUsed}} {
		if pair[0] != nil && pair[1] != nil && *pair[0] >= 0 && *pair[1] >= 0 {
			q[name] = max(0, *pair[0]-*pair[1])
		}
	}
	return M{"limit": *data.Count, "used": *data.Used, "slots": max(0, *data.Count-*data.Used), "remaining": q}, nil
}

type linode struct{}

func (linode) Inventory(ctx context.Context, c config) (M, error) {
	key := c.Key
	var body struct{ Results *int }
	if e := request(ctx, "https://api.linode.com/v4/linode/instances?page_size=25", key, "", nil, &body); e != nil {
		return nil, e
	}
	if body.Results == nil || *body.Results < 0 {
		return nil, invalid
	}
	return M{"used": *body.Results}, nil
}

type vultr struct{}

func (vultr) Inventory(ctx context.Context, c config) (M, error) {
	key := c.Key
	var body struct{ Meta struct{ Total *int } }
	if e := request(ctx, "https://api.vultr.com/v2/instances", key, "", nil, &body); e != nil {
		return nil, e
	}
	if body.Meta.Total == nil || *body.Meta.Total < 0 {
		return nil, invalid
	}
	return M{"used": *body.Meta.Total}, nil
}

type upcloud struct{}

func (upcloud) Inventory(ctx context.Context, c config) (M, error) {
	key := c.Key
	var body struct {
		Account struct {
			Credits *float64
			Limits  struct {
				Cores, Memory *int
				Storage       *int `json:"storage_total"`
			} `json:"resource_limits"`
		}
	}
	if e := request(ctx, "https://api.upcloud.com/1.3/account", key, "", nil, &body); e != nil {
		return nil, e
	}
	a := body.Account
	if a.Credits == nil && a.Limits.Cores == nil {
		return nil, invalid
	}
	return M{"credits": a.Credits, "cores": a.Limits.Cores, "memory": a.Limits.Memory, "storage": a.Limits.Storage}, nil
}
