package uikit

import "github.com/a-h/templ"

type ListRowProps struct {
	Actions templ.Component
	// Archived and Done dim the row; Done also strikes its title through.
	Archived    bool
	Class       string
	Done        bool
	Href        string
	ID          string
	Kind        string
	Labels      []string
	LinkAttrs   templ.Attributes
	Primary     templ.Component
	PrimaryMeta templ.Component
	Subject     string
	What        string
	When        string
}

func listRowClass(p ListRowProps) string {
	class := p.Class
	if p.Archived || p.Done {
		class += " [&_[data-slot=mail-row-summary]]:opacity-60"
	}
	if p.Done {
		class += " [&_[data-slot=list-row-title]]:line-through"
	}
	return class
}
