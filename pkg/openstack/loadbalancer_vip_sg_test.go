package openstack

import (
	"testing"

	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestApplyVIPSecurityGroups(t *testing.T) {
	tests := []struct {
		name        string
		sgIDs       []string
		wantApplied bool
		wantCIDRs   []string
	}{
		{name: "no VIP security groups keeps the allowed CIDRs", sgIDs: nil, wantApplied: false, wantCIDRs: []string{"0.0.0.0/0"}},
		{name: "VIP security groups clear the allowed CIDRs", sgIDs: []string{"sg-1"}, wantApplied: true, wantCIDRs: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svcConf := &serviceConfig{allowedCIDR: []string{"0.0.0.0/0"}}
			assert.Equal(t, tt.wantApplied, applyVIPSecurityGroups(svcConf, tt.sgIDs))
			assert.Equal(t, tt.wantApplied, svcConf.vipSecurityGroups)
			assert.Equal(t, tt.wantCIDRs, svcConf.allowedCIDR)
		})
	}
}

func TestHasLoadBalancerSourceRanges(t *testing.T) {
	tests := []struct {
		name    string
		service *corev1.Service
		want    bool
	}{
		{name: "none", service: &corev1.Service{}, want: false},
		{name: "spec", service: &corev1.Service{Spec: corev1.ServiceSpec{LoadBalancerSourceRanges: []string{"10.0.0.0/8"}}}, want: true},
		{name: "annotation", service: &corev1.Service{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{corev1.AnnotationLoadBalancerSourceRangesKey: "10.0.0.0/8"}}}, want: true},
		{name: "blank annotation", service: &corev1.Service{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{corev1.AnnotationLoadBalancerSourceRangesKey: " "}}}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, hasLoadBalancerSourceRanges(tt.service))
		})
	}
}
