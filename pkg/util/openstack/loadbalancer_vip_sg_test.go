package openstack

import (
	"fmt"
	"net/http"
	"testing"

	th "github.com/gophercloud/gophercloud/v2/testhelper"
	fakeclient "github.com/gophercloud/gophercloud/v2/testhelper/client"
	"github.com/stretchr/testify/assert"
)

func TestGetLoadBalancerVIPSecurityGroupIDs(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []string
	}{
		{name: "with VIP security groups", body: `{"loadbalancer": {"id": "lb-1", "vip_sg_ids": ["sg-1", "sg-2"]}}`, want: []string{"sg-1", "sg-2"}},
		{name: "without the field", body: `{"loadbalancer": {"id": "lb-1"}}`, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeServer := th.SetupHTTP()
			defer fakeServer.Teardown()
			fakeServer.Mux.HandleFunc("/lbaas/loadbalancers/lb-1", func(w http.ResponseWriter, r *http.Request) {
				th.TestMethod(t, r, http.MethodGet)
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, tt.body)
			})

			got, err := GetLoadBalancerVIPSecurityGroupIDs(t.Context(), fakeclient.ServiceClient(fakeServer), "lb-1")
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
