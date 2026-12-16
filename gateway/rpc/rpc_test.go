package rpc

import (
	"net/url"
	"testing"
)

func TestDiscovery(t *testing.T) {
	ser := &ServiceDiscovery{serverList: make(map[string]string)}
	key := "/microservices/user-svr/test"
	ser.SetServiceList(key, `{"endpoints":["grpc://user:8669","http://user:8668"]}`)
	u, err := url.Parse(ser.GetHttpEndPoint())
	if err != nil || u.Host != "user:8668" {
		t.Fatalf("unexpected user endpoint %v: %v", u, err)
	}
	ser.DelServiceList(key)
	if len(ser.GetServices()) != 0 {
		t.Fatal("removed service is still registered")
	}
}
