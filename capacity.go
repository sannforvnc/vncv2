package main

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"net/http"
	"slices"
)

type size struct {
	Slug                string
	VCPUs, Memory, Disk int
	Available           bool
	Monthly             float64 `json:"price_monthly"`
	Transfer            float64
	Regions             []string
}
type distribution struct {
	Slug, Status string
	Public       bool
	Min          int `json:"min_disk_size"`
	Regions      []string
}

// Only expose a complete catalog. Credentials limited to account & droplet
// reads can still monitor quota, but must not participate in allocation.
func catalog(ctx context.Context, key string, info M) {
	plans := []size{}
	images := []distribution{}
	for _, kind := range []string{"sizes", "images"} {
		for page := 1; ; page++ {
			if page > 20 {
				return
			}
			url := fmt.Sprintf("https://api.digitalocean.com/v2/%s?page=%d&per_page=200", kind, page)
			if kind == "images" {
				url += "&type=distribution"
			}
			var res struct {
				Sizes  []size
				Images []distribution
				Meta   struct{ Total *int }
			}
			if request(ctx, url, key, "", nil, &res) != nil || res.Meta.Total == nil {
				return
			}
			plans = append(plans, res.Sizes...)
			images = append(images, res.Images...)
			n := len(plans)
			if kind == "images" {
				n = len(images)
			}
			if n == *res.Meta.Total {
				break
			}
			if n > *res.Meta.Total || len(res.Images)+len(res.Sizes) == 0 {
				return
			}
		}
	}
	info["plans"] = slices.DeleteFunc(plans, func(s size) bool {
		return !s.Available || s.Slug == "" || s.Monthly <= 0 || s.Disk <= 0 || s.Memory <= 0 || s.VCPUs <= 0
	})
	info["images"] = slices.DeleteFunc(images, func(i distribution) bool { return !i.Public || i.Status != "available" || i.Slug == "" || i.Min <= 0 })
}

type hold struct{ ID, Region, Plan, Image string }

func reserve(ctx context.Context, tx pgx.Tx, u user, x hold) (string, error) {
	// Serialize admission only. A separate SELECT after the lock sees preceding commits.
	if _, e := tx.Exec(ctx, "select pg_advisory_xact_lock(992771)"); e != nil {
		return "", e
	}
	var service string
	e := tx.QueryRow(ctx, `select service from resource_reservations where id=$1 and actor=$2 and region=$3 and plan=$4 and image=$5 and released is null and expires>now()`, x.ID, u.ID, x.Region, x.Plan, x.Image).Scan(&service)
	if e == nil {
		return service, nil
	}
	if e != pgx.ErrNoRows {
		return "", e
	}
	e = tx.QueryRow(ctx, `insert into resource_reservations(id,service,version,actor,region,plan,image,expires)
 select $1,a.service,a.version,$2,$3,$4,$5,now()+interval '5 minutes'
 from allocation_pool a join provider_accounts p on p.service=a.service and p.version=a.version,
 lateral jsonb_array_elements(a.inventory->'plans') s,
 lateral jsonb_array_elements(a.inventory->'images') i
 where a.available>0 and a.region_filter=$3 and s->>'Slug'=$4 and i->>'Slug'=$5
 and (s->'Regions') ? $3 and (i->'Regions') ? $3 and (s->>'Disk')::int>=(i->>'min_disk_size')::int
 order by a.priority,(s->>'price_monthly')::numeric,a.available desc,a.service limit 1 for update of p
 returning service`, x.ID, u.ID, x.Region, x.Plan, x.Image).Scan(&service)
	if e == pgx.ErrNoRows {
		return "", invalid
	}
	return service, e
}

func capacity(r *http.Request, u user) (any, error) {
	ctx := r.Context()
	if r.Method == "GET" {
		return rows(ctx, `select a.service,a.reserved,a.available,a.region_filter,a.inventory->'plans' plans,a.inventory->'images' images,
 (select jsonb_agg(jsonb_build_object('id',id,'expires',expires,'region',region,'plan',plan,'image',image)) from resource_reservations where service=a.service and released is null and expires>now()) holds
 from allocation_pool a where a.service like 'DigitalOcean:%' order by priority,service`)
	}
	var x hold
	if r.Method != "POST" || u.Role != "superadmin" || read(r, &x) != nil || len(x.ID) != 36 {
		return nil, invalid
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	var service string
	if x.Region == "" {
		e = tx.QueryRow(ctx, "update resource_reservations set released=now() where id=$1 and released is null and expires>now() returning service", x.ID).Scan(&service)
	} else {
		service, e = reserve(ctx, tx, u, x)
	}
	if e != nil {
		return nil, e
	}
	return service, audit(ctx, tx, u, "allocation.trial", M{"service": service, "request": x})
}
