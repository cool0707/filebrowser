package icons

import "testing"

func TestShareTargetOnlyInAppManifest(t *testing.T) {
	prev := CachedManifest
	t.Cleanup(func() { CachedManifest = prev })
	CachedManifest = generatePWAManifest("App", "", "/testing/", "", "", "", "", "", "", "")

	target := CachedManifest.ShareTarget
	if target == nil || target.Action != "/testing/share-target" || target.Method != "POST" {
		t.Fatalf("unexpected share target: %+v", target)
	}
	share, ok := ManifestForShare("/testing/", "/testing/public/share/abc123XYZ-_/", "", "")
	if !ok {
		t.Fatal("expected a manifest for the share")
	}
	if share.ShareTarget != nil {
		t.Fatal("the manifest of a share must not have a share target")
	}
	if CachedManifest.ShareTarget == nil {
		t.Fatal("the manifest of the app lost its share target")
	}
}
