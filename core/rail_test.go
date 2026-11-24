package core

import "testing"

func TestRailShown(t *testing.T) {
	var st Settings
	if !RailShown(st, "starred") || !RailShown(st, "sent") {
		t.Fatal("every button shows by default")
	}
	st.RailHidden = SetRailShown(st, "junk", false)
	st.RailHidden = SetRailShown(st, "starred", false)
	if st.RailHidden != "starred,junk" || RailShown(st, "junk") || RailShown(st, "starred") {
		t.Fatalf("hidden: %q", st.RailHidden)
	}
	st.RailHidden = SetRailShown(st, "starred", true)
	if st.RailHidden != "junk" || !RailShown(st, "starred") {
		t.Fatalf("shown again: %q", st.RailHidden)
	}
	if err := (Settings{RailHidden: "sent"}).validate(nil); err == nil {
		t.Fatal("Sent cannot be hidden")
	}
	st.RailHidden = "sent,trash,drafts"
	if !RailShown(st, "sent") || !RailShown(st, "trash") || !RailShown(st, "drafts") {
		t.Fatal("Sent, Drafts and Trash cannot be hidden")
	}
}
