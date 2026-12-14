// Copyright Red Hat
// SPDX-License-Identifier: Apache-2.0

package seaplane

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	seaplaneclientset "github.com/openshift-online/rosa-seaplane-api/clientset"
	hfrest "github.com/openshift-online/rosa-seaplane-api/clientset/rest"
)

var _ = Describe("Hosted-cluster token", func() {
	It("exchanges the signed cluster subresource response for a v1 exec credential", func(ctx SpecContext) {
		expires := time.Now().UTC().Add(15 * time.Minute).Truncate(time.Second)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			Expect(r.Method).To(Equal(http.MethodPost))
			Expect(r.URL.Path).To(Equal("/api/v0/clusters/my-cluster/token"))
			Expect(r.Header.Get("Authorization")).To(HavePrefix("AWS4-HMAC-SHA256"))
			w.Header().Set("Content-Type", "application/json")
			Expect(json.NewEncoder(w).Encode(map[string]any{
				"token": "example.jwt.signature", "expirationTimestamp": expires,
			})).To(Succeed())
		}))
		DeferCleanup(server.Close)
		client, err := seaplaneclientset.NewForConfig(&hfrest.Config{
			Host: server.URL, Region: "us-east-1", AccountID: "123456789012",
			AWSConfig: aws.Config{Credentials: credentials.NewStaticCredentialsProvider("example", "example", "")},
		})
		Expect(err).NotTo(HaveOccurred())

		credential, err := ClusterToken(ctx, client, "my-cluster")
		Expect(err).NotTo(HaveOccurred())
		Expect(credential.Kind).To(Equal("ExecCredential"))
		Expect(credential.APIVersion).To(Equal("client.authentication.k8s.io/v1"))
		Expect(credential.Status.Token).To(Equal("example.jwt.signature"))
		Expect(credential.Status.ExpirationTimestamp.Time).To(Equal(expires))
	})
})
