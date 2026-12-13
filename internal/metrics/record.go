package metrics

import (
	"context"
	"time"

	"github.com/rollwright/waas/internal/ci"
	"github.com/rollwright/waas/internal/config"
	"github.com/rollwright/waas/internal/dashboard"
	"github.com/rollwright/waas/internal/env"
)

// Settings are where deliveries are recorded and how WaaS signs in there.
type Settings struct {
	// WaaSURL is the WaaS UI; CustomURL an endpoint of your own, Name its
	// name. One or the other; neither, nothing is recorded.
	WaaSURL, CustomURL, Name string
	// ServiceLink is where a delivery recorded to CustomURL can be seen, a
	// template; "" is the endpoint's answer.
	ServiceLink string
	// Key is the endpoint's key; "" sends the CI's OIDC token (IDToken
	// where the CI can't be asked for one).
	Key, IDToken string
}

// From is where waas.yaml's dashboards.deliveries records deliveries;
// nowhere when d doesn't say.
func From(d *config.Dashboards) Settings {
	if d == nil || d.Deliveries == nil {
		return Settings{}
	}
	if w := d.Deliveries.WaaS; w != nil {
		return Settings{WaaSURL: w.URL}
	}
	c := d.Deliveries.Custom
	return Settings{CustomURL: c.URL, Name: c.Name, ServiceLink: c.ServiceLink}
}

// WithSecrets is s signing in with $WAAS_API_KEY or $WAAS_API_ID_TOKEN.
func (s Settings) WithSecrets() Settings {
	s.Key, s.IDToken = env.Get(env.APIKey, ""), env.Get(env.APIIDToken, "")
	return s
}

// Record records d where s says, the run's commit, author, message and
// links filled in from c. It answers where the delivery can be seen, a
// link labelled with the dashboard's name (WaaS for the WaaS UI); its URL
// is "" when nowhere. recorded is false when no endpoint is set.
func (s Settings) Record(ctx context.Context, c ci.Context, d Delivery) (link dashboard.Link, recorded bool, err error) {
	endpoint, err := Endpoint(s.WaaSURL, s.CustomURL)
	if err != nil || endpoint == "" {
		return link, false, err
	}
	token, err := ci.ApiToken(ctx, c, s.Key, s.IDToken)
	if err != nil {
		return link, false, err
	}
	e := c.Event()
	d.Timestamp = Stamp(time.Now())
	d.Commit = Short(c.Commit())
	d.Author, d.TriggeredBy, d.Message = e.Actor, e.Actor, e.Message
	d.RunURL, d.RunID = e.URL, e.RunID
	rec, err := API{URL: endpoint, Token: token}.Record(ctx, d)
	if err != nil {
		return link, false, err
	}
	name := s.Name
	if s.WaaSURL != "" {
		name = "WaaS"
	}
	return dashboard.Deliveries(name, Link(s.ServiceLink, s.WaaSURL, rec, d), d.Service, d.Environment), true, nil
}
