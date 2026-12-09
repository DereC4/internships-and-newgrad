package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func parseSimplifyCategories(results string, isNewGrad bool) []JobListing {
	var categoryJobs []JobListing
	var categories map[string]string

	if isNewGrad {
		categories = map[string]string{
			"Software Engineering": "## 💻 Software Engineering New Grad Roles",
			"Product Management":   "## 📱 Product Management New Grad Roles",
			"Data Science / AI":    "## 🤖 Data Science, AI & Machine Learning New Grad Roles",
			"Quant Finance":        "## 📈 Quantitative Finance New Grad Roles",
			"Hardware Engineering": "## 🔧 Hardware Engineering New Grad Roles",
		}
	} else {
		categories = map[string]string{
			"Software Engineering": "## 💻 Software Engineering Internship Roles",
			"Product Management":   "## 📱 Product Management Internship Roles",
			"Data Science / AI":    "## 🤖 Data Science, AI & Machine Learning Internship Roles",
			"Quant Finance":        "## 📈 Quantitative Finance Internship Roles",
			"Hardware Engineering": "## 🔧 Hardware Engineering Internship Roles",
		}
	}

	for catName, header := range categories {
		_, afterHeader, foundHeader := strings.Cut(results, header)
		if !foundHeader {
			continue
		}

		tableBlock, _, _ := strings.Cut(afterHeader, "</table>")
		tableBlock = tableBlock + "</table>"

		category := ""
		if catName == "Software Engineering" {
			category = "SWE"
		} else if catName == "Quant Finance" {
			category = "Quant"
		} else if catName == "Product Management" || catName == "Hardware Engineering" {
			category = "Other"
		}
		parsedJobs := parseSimplify(tableBlock, isNewGrad, category)

		fmt.Printf("-> Found %d jobs under category: [%s]\n", len(parsedJobs), catName)
		categoryJobs = append(categoryJobs, parsedJobs...)
	}

	fmt.Println()
	return categoryJobs
}

func parseSimplify(rawHTML string, isNewGrad bool, category string) []JobListing {
	var jobs []JobListing
	var lastCompany string

	_, afterTbody, foundStart := strings.Cut(rawHTML, "<tbody>")
	tbodyContent, _, foundEnd := strings.Cut(afterTbody, "</tbody>")
	if !foundStart || !foundEnd {
		return nil
	}

	rows := strings.Split(tbodyContent, "<tr>")

	for _, row := range rows {
		row = strings.TrimSpace(row)
		if row == "" {
			continue
		}
		row = strings.ReplaceAll(row, "<td align=\"center\">", "<td>")

		cols := strings.Split(row, "<td>")
		if len(cols) < 6 {
			continue
		}

		appCell := cols[4]

		if strings.Contains(appCell, "🔒") {
			continue
		}

		var appURL string
		if strings.Contains(appCell, "href=\"") {
			_, afterHref, _ := strings.Cut(appCell, "href=\"")
			appURL, _, _ = strings.Cut(afterHref, "\"")
		}

		if appURL == "" {
			continue
		}

		company := cleanCompanyName(cleanHTML(cols[1]))
		role := cleanHTML(cols[2])
		location := cleanHTML(cols[3])
		age := cleanHTML(cols[5])

		if company == "↳" || company == "" {
			company = lastCompany
		} else {
			lastCompany = company
		}

		jobs = append(jobs, JobListing{
			Company:  company,
			Role:     role,
			Location: location,
			Link:     appURL,
			Age:      age,
			NewGrad:  isNewGrad,
			Category: category,
		})
	}

	return jobs
}

// vansh publishes a listings.json alongside the README, so read that instead of scraping the table
type vanshListing struct {
	CompanyName string   `json:"company_name"`
	Title       string   `json:"title"`
	Locations   []string `json:"locations"`
	URL         string   `json:"url"`
	DatePosted  int64    `json:"date_posted"`
	Sponsorship string   `json:"sponsorship"`
	Active      bool     `json:"active"`
	IsVisible   bool     `json:"is_visible"`
}

func parseVansh(rawJSON string, isNewGrad bool) []JobListing {
	var listings []vanshListing
	if err := json.Unmarshal([]byte(rawJSON), &listings); err != nil {
		fmt.Printf("[WARN] could not decode vansh listings.json: %v\n", err)
		return nil
	}

	var jobs []JobListing
	for _, listing := range listings {
		if !listing.Active || !listing.IsVisible || listing.URL == "" {
			continue
		}

		// keep the same utm tag vansh's README puts on every link
		link := listing.URL
		if strings.Contains(link, "?") {
			link += "&utm_source=github-vansh-ouckah"
		} else {
			link += "?utm_source=github-vansh-ouckah"
		}

		// same sponsorship emojis vansh's README adds to the role
		role := listing.Title
		switch listing.Sponsorship {
		case "Does Not Offer Sponsorship":
			role += " 🛂"
		case "U.S. Citizenship is Required":
			role += " 🇺🇸"
		}

		jobs = append(jobs, JobListing{
			Company:  listing.CompanyName,
			Role:     role,
			Location: strings.Join(listing.Locations, ", "),
			Link:     link,
			Age:      convertUnixDate(listing.DatePosted),
			NewGrad:  isNewGrad,
		})
	}

	return jobs
}

func parseSpeedyApply(rawMarkdown string) []JobListing {
	var jobs []JobListing

	sections := []struct{ start, end string }{
		{"<!-- TABLE_FAANG_START -->", "<!-- TABLE_FAANG_END -->"},
		{"<!-- TABLE_QUANT_START -->", "<!-- TABLE_QUANT_END -->"},
		{"<!-- TABLE_START -->", "<!-- TABLE_END -->"},
	}

	for _, sec := range sections {
		_, afterStart, foundStart := strings.Cut(rawMarkdown, sec.start)
		if !foundStart {
			continue
		}

		tableContent, _, foundEnd := strings.Cut(afterStart, sec.end)
		if !foundEnd {
			continue
		}

		for _, line := range strings.Split(tableContent, "\n") {
			line = strings.TrimSpace(line)

			if !strings.HasPrefix(line, "|") || strings.Contains(line, "---") || strings.Contains(line, "Company") {
				continue
			}

			cols := strings.Split(line, "|")
			if len(cols) < 7 {
				continue
			}

			var appCell, ageCell string

			if len(cols) >= 8 {
				appCell = cols[5]
				ageCell = cols[6]
			} else {
				// cols[1]=Company, cols[2]=Role, cols[3]=Location, cols[4]=Link, cols[5]=Age
				appCell = cols[4]
				ageCell = cols[5]
			}

			if strings.Contains(appCell, "🔒") {
				continue
			}

			_, afterHref, foundHref := strings.Cut(appCell, "href=\"")
			if !foundHref {
				continue
			}
			appURL, _, _ := strings.Cut(afterHref, "\"")

			jobs = append(jobs, JobListing{
				Company:  cleanHTML(cols[1]),
				Role:     cleanHTML(cols[2]),
				Location: cleanHTML(cols[3]),
				Link:     appURL,
				Age:      cleanHTML(ageCell),
				NewGrad:  false,
			})
		}
	}

	return jobs
}

func parseSandesh(rawMarkdown string) []JobListing {
	var jobs []JobListing
	var lastCompany string

	// this is the markdown as of 8/1/2026
	_, afterTableHead, foundTable := strings.Cut(rawMarkdown, "| Company | Role | Location | Apply | Added |")
	if !foundTable {
		return nil
	}

	tableContent, _, _ := strings.Cut(afterTableHead, "Newest entries go at the top.🔝")

	lines := strings.Split(tableContent, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)

		if !strings.HasPrefix(line, "|") || strings.Contains(line, "---") {
			continue
		}

		cols := strings.Split(line, "|")
		if len(cols) < 6 {
			continue
		}

		// cols[0] = "" (prefix split)
		// cols[1] = Company
		// cols[2] = Role
		// cols[3] = Location
		// cols[4] = Apply Link: [apply](https://...)
		// cols[5] = Added Date: 2026-07-21 or "-"
		applyCell := cols[4]

		if strings.Contains(line, "🔒") || strings.Contains(applyCell, "🔒") {
			continue
		}

		var appURL string
		if strings.Contains(applyCell, "](") {
			_, afterURL, foundURL := strings.Cut(applyCell, "](")
			if foundURL {
				appURL, _, _ = strings.Cut(afterURL, ")")
			}
		}

		if appURL == "" {
			continue
		}

		company := cleanHTML(cols[1])
		role := cleanHTML(cols[2])
		location := cleanHTML(cols[3])
		rawDate := cleanHTML(cols[5])

		age := convertISODate(rawDate)

		if company == "↳" || company == "" {
			company = lastCompany
		} else {
			lastCompany = company
		}

		jobs = append(jobs, JobListing{
			Company:  company,
			Role:     role,
			Location: location,
			Link:     appURL,
			Age:      age,
			NewGrad:  false,
		})
	}

	return jobs
}

func parseZapply(rawMarkdown string, isNewGrad bool) []JobListing {
	var jobs []JobListing

	// it's alr nicely wrapped up each section into a details dropdown menu
	sections := strings.Split(rawMarkdown, "<details>")

	for _, sec := range sections {
		if !strings.Contains(sec, "</details>") {
			continue
		}

		if strings.Contains(sec, "Other Internships") || strings.Contains(sec, "Other Jobs") || strings.Contains(sec, "Business & Operations") {
			continue
		}

		tableContent, _, _ := strings.Cut(sec, "</details>")
		lines := strings.Split(tableContent, "\n")

		var lastCompany string

		for _, line := range lines {
			line = strings.TrimSpace(line)

			if !strings.HasPrefix(line, "|") || strings.Contains(line, "---") || strings.Contains(line, "Company") {
				continue
			}

			cols := strings.Split(line, "|")
			if len(cols) < 7 {
				continue
			}

			// cols[0] = "" (prefix split)
			// cols[1] = Company (**ByteDance**)
			// cols[2] = Role
			// cols[3] = Location
			// cols[4] = Posted
			// cols[5] = Visa / Sponsorship
			// cols[6] = Apply Link
			applyCell := cols[6]

			if strings.Contains(line, "🔒") || strings.Contains(applyCell, "🔒") {
				continue
			}

			var appURL string
			if strings.Contains(applyCell, "href=\"") {
				_, afterHref, _ := strings.Cut(applyCell, "href=\"")
				appURL, _, _ = strings.Cut(afterHref, "\"")
			} else if strings.Contains(applyCell, "](") {
				_, afterURL, _ := strings.Cut(applyCell, "](")
				appURL, _, _ = strings.Cut(afterURL, ")")
			}

			if appURL == "" || appURL == "#" {
				continue
			}

			company := cleanCompanyName(cleanHTML(cols[1]))
			role := cleanHTML(cols[2])
			location := cleanHTML(cols[3])
			age := convertZapplyWeeks(convertZapplyMinutes(convertZapplyHours(cleanHTML(cols[4]))))

			if company == "↳" || company == "" {
				company = lastCompany
			} else {
				lastCompany = company
			}

			jobs = append(jobs, JobListing{
				Company:  company,
				Role:     role,
				Location: location,
				Link:     appURL,
				Age:      age,
				NewGrad:  isNewGrad,
			})
		}
	}

	return jobs
}

func parseZShah(rawMarkdown string) []JobListing {
	var jobs []JobListing

	sections := []string{
		"## Summer 2027",
		"## Fall 2026",
		"## Recently posted",
	}

	for _, secHeader := range sections {
		_, afterSec, foundSec := strings.Cut(rawMarkdown, secHeader)
		if !foundSec {
			continue
		}

		secContent, _, _ := strings.Cut(afterSec, "## ")
		lines := strings.Split(secContent, "\n")

		var lastCompany string

		for _, line := range lines {
			line = strings.TrimSpace(line)

			if !strings.HasPrefix(line, "|") || strings.Contains(line, "---") || strings.Contains(line, "Company") {
				continue
			}

			cols := strings.Split(line, "|")
			if len(cols) < 8 {
				continue
			}

			// cols[0] = "" (prefix split)
			// cols[1] = Company (Pentair, Virtu Financial ✓)
			// cols[2] = Role + Emojis (e.g. 🛂 🆕)
			// cols[3] = Category
			// cols[4] = Location
			// cols[5] = Skills
			// cols[6] = Posted Date (Aug 03, 2026)
			// cols[7] = Apply Link: [Apply](https://...)
			applyCell := cols[7]

			if strings.Contains(line, "🔒") || strings.Contains(applyCell, "🔒") {
				continue
			}

			var appURL string
			if strings.Contains(applyCell, "](") {
				_, afterURL, foundURL := strings.Cut(applyCell, "](")
				if foundURL {
					appURL, _, _ = strings.Cut(afterURL, ")")
				}
			}

			if appURL == "" || appURL == "#" {
				continue
			}

			company := cleanHTML(cols[1])
			company = strings.TrimSuffix(company, " ✓")
			company = strings.TrimSuffix(company, " 🆁")

			role := cleanHTML(cols[2])

			for _, flag := range []string{"🆕", "🛂", "🇺🇸", "🆁"} {
				role = strings.ReplaceAll(role, flag, "")
			}

			location := cleanHTML(cols[4])
			rawDate := cleanHTML(cols[6])

			// "Aug 03, 2026" into relative age
			age := convertZShahDate(rawDate)

			if company == "↳" || company == "" {
				company = lastCompany
			} else {
				lastCompany = company
			}

			jobs = append(jobs, JobListing{
				Company:  strings.TrimSpace(company),
				Role:     strings.TrimSpace(role),
				Location: location,
				Link:     appURL,
				Age:      age,
				NewGrad:  false,
			})
		}
	}

	return jobs
}

// type Response struct {
//     Status     string // e.g. "200 OK"
//     StatusCode int    // e.g. 200
//     Proto      string // e.g. "HTTP/1.1"
//     ProtoMajor int    // e.g. 1
//     ProtoMinor int    // e.g. 1

//     // Header maps header keys to a list of values
//     Header Header

//     // Body represents the response body as a readable stream
//     Body io.ReadCloser

//     ContentLength    int64
//     TransferEncoding []string
//     Close            bool
//     Uncompressed     bool
//     Trailer          Header
//     Request          *Request
//     TLS              *tls.ConnectionState
// }

func parseNUFTQuant(results string) []JobListing {
	var jobs []JobListing
	sections := strings.Split(results, "\n## ")

	for _, sec := range sections[1:] {
		company, body, ok := strings.Cut(sec, "\n")
		if !ok {
			continue
		}
		company = cleanCompanyName(company)

		_, afterLoc, hasLoc := strings.Cut(body, "**Locations**:")
		if !hasLoc {
			continue
		}
		location, _, _ := strings.Cut(afterLoc, "\n")
		location = strings.TrimSpace(location)
		if location == "" {
			location = "N/A"
		}

		_, tableBody, hasTable := strings.Cut(body, "|Role|Links|")
		if !hasTable {
			continue
		}

		for _, line := range strings.Split(tableBody, "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "|") || strings.HasPrefix(line, "|---") {
				continue
			}
			cols := strings.Split(line, "|")
			if len(cols) < 3 {
				continue
			}
			roleType := strings.TrimSpace(cols[1])
			for _, part := range strings.Split(cols[2], "[✅") {
				label, afterBracket, found := strings.Cut(part, "](")
				if !found {
					continue
				}
				link, _, hasEnd := strings.Cut(afterBracket, ")")
				if !hasEnd || link == "" {
					continue
				}
				role := roleType + " Intern"
				if lbl := strings.TrimSpace(label); lbl != "" {
					role += " - " + lbl
				}
				cat := "Quant"
				switch roleType {
				case "SWE", "DevOps/SRE":
					cat = "SWE"
				case "ML":
					cat = "AI_ML"
				case "HW", "FPGA":
					cat = "Other"
				}
				jobs = append(jobs, JobListing{
					Company:  company,
					Role:     role,
					Location: location,
					Link:     strings.TrimSpace(link),
					Age:      "N/A",
					NewGrad:  false,
					Category: cat,
				})
			}
		}
	}
	return jobs
}
