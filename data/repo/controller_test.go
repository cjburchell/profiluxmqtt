package repo

import (
	"testing"

	"github.com/cjburchell/profiluxmqtt/models"
)

func TestDeleteItemOnlyRemovesRequestedID(t *testing.T) {
	controller := NewController()

	probe1 := models.NewProbe(0)
	probe2 := models.NewProbe(1)

	if err := controller.SetProbe(probe1); err != nil {
		t.Fatalf("SetProbe(%s) failed: %v", probe1.ID, err)
	}
	if err := controller.SetProbe(probe2); err != nil {
		t.Fatalf("SetProbe(%s) failed: %v", probe2.ID, err)
	}

	if err := controller.DeleteProbe(probe1.ID); err != nil {
		t.Fatalf("DeleteProbe(%s) failed: %v", probe1.ID, err)
	}

	if _, err := controller.GetProbe(probe1.ID); err != ErrNotFound {
		t.Fatalf("GetProbe(%s) err = %v, want ErrNotFound", probe1.ID, err)
	}

	if _, err := controller.GetProbe(probe2.ID); err != nil {
		t.Fatalf("GetProbe(%s) err = %v, want nil", probe2.ID, err)
	}
}
