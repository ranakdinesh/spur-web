package messaging

import (
	"testing"

	"github.com/ranakdinesh/spur-web/internal/registry"
)

func TestMessagingManifestIncludesBackendPermissions(t *testing.T) {
	manifest := findMessagingManifest(t)
	permissions := make(map[string]struct{}, len(manifest.Permissions))
	for _, permission := range manifest.Permissions {
		permissions[permission.Key] = struct{}{}
	}

	expected := []string{
		permAnalyticsRead,
		permProvidersRead,
		permProvidersWrite,
		permProvidersTest,
		permTemplatesRead,
		permTemplatesWrite,
		permTemplatesSubmit,
		permContactsRead,
		permContactsWrite,
		permContactsImport,
		permContactsManageConsent,
		permSegmentsRead,
		permSegmentsWrite,
		permCampaignsRead,
		permCampaignsWrite,
		permCampaignsExecute,
		permMessagesRead,
		permMessagesSend,
		permMessagesSendBulk,
		permConversationsRead,
		permConversationsWrite,
		permConversationsAssign,
		permWebhooksRead,
		permWebhooksWrite,
		permWebhooksTest,
		permWebhooksReplay,
		permBillingRead,
		permBillingManage,
	}
	for _, key := range expected {
		if _, ok := permissions[key]; !ok {
			t.Fatalf("manifest is missing permission %q", key)
		}
	}
}

func findMessagingManifest(t *testing.T) registry.ModuleManifest {
	t.Helper()
	for _, manifest := range registry.Manifests() {
		if manifest.Code == "spur-messaging" {
			return manifest
		}
	}
	t.Fatal("spur-messaging manifest not found")
	return registry.ModuleManifest{}
}
