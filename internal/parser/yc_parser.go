package parser

import (
	"fmt"
	"io"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/rakshityadav1868/Job-Extractor/internal/models"
)

// ParseYCJobs parses YC jobs from the provided HTML reader
func ParseYCJobs(r io.Reader) ([]models.Job, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, fmt.Errorf("failed to load document: %w", err)
	}

	var jobs []models.Job

	// Loop over all anchor tags linking to jobs
	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists || !strings.Contains(href, "/jobs/") || !strings.Contains(href, "/companies/") {
			return
		}

		// Clean up job url path (make absolute if relative)
		jobURL := href
		if strings.HasPrefix(href, "/") {
			jobURL = "https://www.ycombinator.com" + href
		}

		// Role title is the text of the anchor tag itself
		title := strings.TrimSpace(s.Text())
		if title == "" {
			return
		}

		// Find the container parent (typically the div container enclosing this job info)
		// Based on verified structure, this is parent div containing both company links and job link
		container := s.Parent()

		// Company URL and Name
		companyURL := ""
		companyName := ""
		companyLinkNode := container.Find(`a[href^="/companies/"]`).Not(`[href*="/jobs/"]`)
		if companyLinkNode.Length() > 0 {
			if compHref, ok := companyLinkNode.Attr("href"); ok {
				if strings.HasPrefix(compHref, "/") {
					companyURL = "https://www.ycombinator.com" + compHref
				} else {
					companyURL = compHref
				}
			}
			spanNode := companyLinkNode.Find("span").First()
			if spanNode.Length() > 0 {
				companyName = strings.TrimSpace(spanNode.Text())
				// Remove suffix like " (S19)"
				if idx := strings.Index(companyName, " ("); idx != -1 {
					companyName = companyName[:idx]
				}
			}
		}

		// Sibling mobile fallback for company name
		if companyName == "" {
			sibling := container.Prev()
			if sibling.Length() > 0 {
				spanNode := sibling.Find("span").First()
				if spanNode.Length() > 0 {
					companyName = strings.TrimSpace(spanNode.Text())
					if idx := strings.Index(companyName, " ("); idx != -1 {
						companyName = companyName[:idx]
					}
				}
			}
		}

		// If still empty, use a placeholder or skip
		if companyName == "" {
			companyName = "Unknown Company"
		}

		// Location
		location := "Remote / Unknown"
		metaDiv := container.Find("div.flex.flex-wrap.items-center")
		if metaDiv.Length() > 0 {
			var parts []string
			metaDiv.Find("div").Each(func(j int, item *goquery.Selection) {
				text := strings.TrimSpace(item.Text())
				if text != "" && text != "•" {
					parts = append(parts, text)
				}
			})
			if len(parts) > 0 {
				location = parts[len(parts)-1]
			}
		}

		// Build and append job struct
		jobs = append(jobs, models.Job{
			Company:       companyName,
			Title:         title,
			Location:      location,
			JobURL:        jobURL,
			CompanyURL:    companyURL,
			Source:        "YC Jobs",
			AppliedStatus: models.StatusNotApplied,
		})
	})

	return jobs, nil
}
