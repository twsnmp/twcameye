package ui

import (
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/twsnmp/twcameye/internal/store"
)

func TestAppUIMountWorkspaceAndLayout(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "調査データ", "twcameye.db"))
	if err != nil {
		t.Fatalf("store.Open failed: %v", err)
	}
	defer st.Close()

	appUI, err := NewAppUI(nil, st)
	if err != nil {
		t.Fatalf("NewAppUI failed: %v", err)
	}

	uiTree := fluidui.NewUI()
	if err := uiTree.AddTree(appUI.buildRoot()); err != nil {
		t.Fatalf("AddTree failed: %v", err)
	}
	if err := appUI.mountWorkspace(uiTree); err != nil {
		t.Fatalf("mountWorkspace failed: %v", err)
	}
	if err := uiTree.Layout(fluidui.Rect{W: 1440, H: 900}); err != nil {
		t.Fatalf("Layout failed: %v", err)
	}

	saved, err := appUI.workspace.SaveJSON()
	if err != nil {
		t.Fatalf("SaveJSON failed: %v", err)
	}
	if err := appUI.workspace.RestoreJSON(saved); err != nil {
		t.Fatalf("RestoreJSON failed: %v", err)
	}
	if err := appUI.resetLayout(); err != nil {
		t.Fatalf("resetLayout failed: %v", err)
	}
}
