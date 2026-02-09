package format

import (
	"fmt"
	"io"
	"text/tabwriter"
)

// TableFormatter writes data as aligned text tables using tabwriter.
type TableFormatter struct{}

func (f *TableFormatter) FormatPages(w io.Writer, pages []PageRow) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tTITLE\tSPACE\tSTATUS\tVERSION")
	for _, p := range pages {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%d\n", p.ID, p.Title, p.Space, p.Status, p.Version)
	}
	return tw.Flush()
}

func (f *TableFormatter) FormatRichPages(w io.Writer, pages []RichPageRow) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tTITLE\tSPACE\tCREATED BY\tCREATED\tMODIFIED BY\tMODIFIED")
	for _, p := range pages {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			p.ID, p.Title, p.Space, p.CreatedBy, p.CreatedDate, p.ModifiedBy, p.ModifiedDate)
	}
	return tw.Flush()
}

func (f *TableFormatter) FormatPage(w io.Writer, page PageDetail) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "ID:\t%s\n", page.ID)
	fmt.Fprintf(tw, "Title:\t%s\n", page.Title)
	fmt.Fprintf(tw, "Space:\t%s\n", page.Space)
	fmt.Fprintf(tw, "Status:\t%s\n", page.Status)
	fmt.Fprintf(tw, "Version:\t%d\n", page.Version)
	if page.CreatedBy != "" {
		fmt.Fprintf(tw, "Created By:\t%s\n", page.CreatedBy)
	}
	if page.CreatedDate != "" {
		fmt.Fprintf(tw, "Created:\t%s\n", page.CreatedDate)
	}
	if page.ModifiedBy != "" {
		fmt.Fprintf(tw, "Modified By:\t%s\n", page.ModifiedBy)
	}
	if page.ModifiedDate != "" {
		fmt.Fprintf(tw, "Modified:\t%s\n", page.ModifiedDate)
	}
	if page.URL != "" {
		fmt.Fprintf(tw, "URL:\t%s\n", page.URL)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if page.Body != "" {
		fmt.Fprintf(w, "\n--- Body ---\n%s\n", page.Body)
	}
	return nil
}

func (f *TableFormatter) FormatSpaces(w io.Writer, spaces []SpaceRow) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "KEY\tNAME\tTYPE\tSTATUS")
	for _, s := range spaces {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", s.Key, s.Name, s.Type, s.Status)
	}
	return tw.Flush()
}

func (f *TableFormatter) FormatSpace(w io.Writer, space SpaceDetail) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "Key:\t%s\n", space.Key)
	fmt.Fprintf(tw, "Name:\t%s\n", space.Name)
	fmt.Fprintf(tw, "Type:\t%s\n", space.Type)
	fmt.Fprintf(tw, "Status:\t%s\n", space.Status)
	if space.Description != "" {
		fmt.Fprintf(tw, "Description:\t%s\n", space.Description)
	}
	if space.URL != "" {
		fmt.Fprintf(tw, "URL:\t%s\n", space.URL)
	}
	return tw.Flush()
}

func (f *TableFormatter) FormatSearch(w io.Writer, results []SearchRow, totalSize int) error {
	fmt.Fprintf(w, "Found %d results\n\n", totalSize)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "TITLE\tTYPE\tSPACE\tEXCERPT")
	for _, r := range results {
		excerpt := r.Excerpt
		if len(excerpt) > 80 {
			excerpt = excerpt[:77] + "..."
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", r.Title, r.Type, r.Space, excerpt)
	}
	return tw.Flush()
}

func (f *TableFormatter) FormatMessage(w io.Writer, msg string) error {
	_, err := fmt.Fprintln(w, msg)
	return err
}
