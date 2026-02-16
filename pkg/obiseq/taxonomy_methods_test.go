package obiseq

import "testing"

func TestSetScientificNameKeepsExistingValueWhenTaxonIsUnavailable(t *testing.T) {
	sequence := NewBioSequence("seq1", []byte("ACGT"), "")
	sequence.SetAttribute("taxid", "999999999")
	sequence.SetAttribute("scientific_name", "Existing species name")

	name := sequence.SetScientificName(nil)

	if name != "Existing species name" {
		t.Fatalf("expected returned scientific name to keep existing value, got %q", name)
	}

	got, ok := sequence.GetStringAttribute("scientific_name")
	if !ok {
		t.Fatal("scientific_name attribute was removed")
	}
	if got != "Existing species name" {
		t.Fatalf("expected scientific_name attribute to remain unchanged, got %q", got)
	}
}

func TestSetScientificNameSetsNAToMissingValueWhenTaxonIsUnavailable(t *testing.T) {
	sequence := NewBioSequence("seq1", []byte("ACGT"), "")
	sequence.SetAttribute("taxid", "999999999")

	name := sequence.SetScientificName(nil)

	if name != "NA" {
		t.Fatalf("expected returned scientific name to be NA, got %q", name)
	}

	got, ok := sequence.GetStringAttribute("scientific_name")
	if !ok {
		t.Fatal("scientific_name attribute was not created")
	}
	if got != "NA" {
		t.Fatalf("expected scientific_name attribute to be NA, got %q", got)
	}
}
