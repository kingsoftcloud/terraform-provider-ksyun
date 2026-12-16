package ksyun

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/helper/resource"
)

func TestAccKsyunPrivateDnsRecordV3_basic(t *testing.T) {
	// var val map[string]interface{}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},

		IDRefreshName: "ksyun_private_dns_record_v3.foo",
		Providers:     testAccProviders,
		// CheckDestroy:  testAccCheckPrivateDnsDestroy,

		Steps: []resource.TestStep{
			{
				Config: testAccPrivateDnsRecordV3Config,
				// Check: resource.ComposeTestCheckFunc(
				// 	testAccCheckPrivateDnsExists("ksyun_private_dns_record_v3.foo", &val),
				// 	testAccCheckPrivateDnsAttributes(&val),
				// ),
			},
		},
	})
}
func TestAccKsyunPrivateDnsRecordV3_update(t *testing.T) {
	// var val map[string]interface{}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},

		IDRefreshName: "ksyun_private_dns_record_v3.foo",
		Providers:     testAccProviders,
		// CheckDestroy:  testAccCheckPrivateDnsDestroy,

		Steps: []resource.TestStep{
			{
				Config: testAccPrivateDnsRecordV3Config,
				// Check: resource.ComposeTestCheckFunc(
				// 	testAccCheckPrivateDnsExists("ksyun_private_dns_record_v3.foo", &val),
				// 	testAccCheckPrivateDnsAttributes(&val),
				// ),
			},
			{
				Config: testAccPrivateDnsRecordV3ConfigUpdate,
				// Check: resource.ComposeTestCheckFunc(
				// 	testAccCheckPrivateDnsExists("ksyun_private_dns_record_v3.foo", &val),
				// 	testAccCheckPrivateDnsAttributes(&val),
				// ),
			},
		},
	})
}

const testAccPrivateDnsRecordV3Config = `
resource "ksyun_private_dns_record_v3" "foo" {
	record_name = "tf-pdns-record"
	record_ttl = 360
	zone_id = "a5ae6bf0-0ff4-472f-af9e-158afab99915"
	type = "CNAME"
	record_value = "tf-record.com"
	priority = 300
	weight = 300
	port = 300
}
`

const testAccPrivateDnsRecordV3ConfigUpdate = `
resource "ksyun_private_dns_record_v3" "foo" {
	record_name = "tf-pdns-record"
	record_ttl = 3600
	zone_id = "a5ae6bf0-0ff4-472f-af9e-158afab99915"
	type = "CNAME"
	record_value = "tf-record.com"
	priority = 300
	weight = 300
	port = 300
}
`
