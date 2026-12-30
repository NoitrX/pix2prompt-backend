package seed

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"pix2prompt-backend/internal/models"
	"pix2prompt-backend/internal/utils"

	"gorm.io/gorm"
)

type seedItem struct {
	CategoryName   string
	CategoryDesc   string
	PortalGeometry string
	CoordCode      string
	Title          string
	Summary        string
	SourceURL      string
	Tags           []string
	PromptTitle    string
	TargetTool     string
	PromptText     string
	Variant        int
}

func Run(db *gorm.DB, uploadDir string) error {
	items := []seedItem{
		{
			CategoryName:   "Dashboard",
			CategoryDesc:   "Operational telemetry panels, split-rail layouts, and dense status monitors.",
			PortalGeometry: "torus",
			CoordCode:      "ORB-01",
			Title:          "Incident Triage Operations Console",
			Summary:        "Split-rail operational console prioritizing failing queue jobs first, paired with an hourly failure histogram and inline retry drawer.",
			SourceURL:      "https://dribbble.com",
			Tags:           []string{"Dark Mode", "Tailwind", "Operations", "Split Rail"},
			PromptTitle:    "Vue 3 Operations Console Layout Prompt",
			TargetTool:     "Cursor / Claude / Gemini",
			PromptText: `Build a responsive incident triage console in Vue 3 (Composition API) and Tailwind CSS.

Layout hierarchy:
1. Left navigation rail (220px desktop, slide-over sheet on mobile with Escape close) grouping Queues, Schedules, and Alerts.
2. Primary workspace focused on active failing jobs: sortable table with Job Name, Queue, Failure Reason, Last Attempt, and an inline Retry button.
3. Secondary compact 24-hour failure bar chart answering "Failed jobs per hour (last 24h)".

Accessibility & states:
- Include explicit empty, loading, and connection-error views with recovery actions.
- Meet 4.5:1 text contrast and 3:1 control border contrast in both dark and light themes.`,
			Variant: 0,
		},
		{
			CategoryName:   "Landing Page",
			CategoryDesc:   "Editorial product introductions, asymmetric hero compositions, and interactive product demos.",
			PortalGeometry: "octahedron",
			CoordCode:      "ORB-02",
			Title:          "Editorial Developer CLI Monograph Page",
			Summary:        "Asymmetric two-column product page pairing serif display typography with an interactive diff preview instead of a 3-card template grid.",
			SourceURL:      "https://themeforest.net",
			Tags:           []string{"Editorial", "Asymmetric", "Serif Display", "Responsive"},
			PromptTitle:    "Editorial Asymmetric Product Landing Prompt",
			TargetTool:     "Claude / v0 / Cursor",
			PromptText: `Create an asymmetric product landing page for a database schema migration tool using Vue 3 and Tailwind CSS.

Structure:
- Top bar with typographic wordmark, Documentation link, Changelog link, and a working light/dark theme switch.
- Asymmetric hero (5/7 split on desktop, single fluid stack on mobile): left side states what the migration runner checks before production deploys, with a primary button "Inspect Live Schema Diff"; right side renders an interactive SQL migration diff inspector with tab switching.
- Follow with a full-width architectural walkthrough comparing lock-safe vs blocking migrations in a clear comparison table.

Constraints:
- Use fluid clamp() typography for headings and avoid three-column icon cards or unverified customer claims.`,
			Variant: 1,
		},
		{
			CategoryName:   "E-commerce",
			CategoryDesc:   "Modular hardware configurators, tactile catalog grids, and distraction-free checkout drawers.",
			PortalGeometry: "icosahedron",
			CoordCode:      "ORB-03",
			Title:          "Mechanical Keyboard Build Configurator",
			Summary:        "Sticky 60/40 product stage with live switch, plate, and keycap selection updating price breakdown and build weight immediately.",
			SourceURL:      "https://dribbble.com",
			Tags:           []string{"Configurator", "E-commerce", "Sticky Stage", "Tailwind"},
			PromptTitle:    "Hardware Configurator Two-Column Stage Prompt",
			TargetTool:     "Cursor / Gemini",
			PromptText: `Implement a two-column hardware configurator page in Vue 3, TypeScript, and Tailwind CSS.

Left stage (sticky on desktop, top gallery on mobile):
- Aspect-ratio 16:10 main preview frame with 4 thumbnail angle selectors using accessible <button> elements and aria-pressed state.

Right specification column:
- Switch type selector (Tactile, Linear, Silent) rendered as radio cards with 3:1 border contrast and clear selected state beyond color alone.
- Live specification summary table updating total weight, actuation force, and price breakdown.
- Primary action button "Add Custom Build to Bag" opening an accessible cart summary drawer.`,
			Variant: 2,
		},
		{
			CategoryName:   "Portfolio",
			CategoryDesc:   "Case-study monographs, numbered archive indexes, and craft-focused engineering portfolios.",
			PortalGeometry: "dodecahedron",
			CoordCode:      "ORB-04",
			Title:          "Indexed Design Engineer Case Archive",
			Summary:        "Numbered archival project index where selecting a row expands architectural notes, live URLs, and measured frame-budget outcomes.",
			SourceURL:      "",
			Tags:           []string{"Editorial", "Archive Index", "Typography", "Minimal"},
			PromptTitle:    "Archival Case Study Index Prompt",
			TargetTool:     "Claude / Cursor",
			PromptText: `Design a design-engineer portfolio index in Vue 3 and Tailwind CSS structured like an archival monograph.

Composition:
1. Header with author name, role, availability note, and direct mailto contact action.
2. Filterable index table of shipped work with columns: Index (01..06), Project Title, Role, Stack, Year, and expandable case notes.
3. Expanding a row reveals architectural constraints, real screenshots with explicit width and height attributes, and a link to the live deployment.

Typography:
- Pair an optical serif display font for project titles with a crisp geometric sans for body notes and monospace only for index numbers.`,
			Variant: 1,
		},
		{
			CategoryName:   "SaaS Application",
			CategoryDesc:   "Multi-pane workspaces, keyboard-first command palettes, and collaborative document editors.",
			PortalGeometry: "torusKnot",
			CoordCode:      "ORB-05",
			Title:          "API Contract Review & Diff Workbench",
			Summary:        "Three-pane engineering workspace linking endpoint tree navigation, OpenAPI schema diffing, and breaking-change annotations.",
			SourceURL:      "https://dribbble.com",
			Tags:           []string{"Workspace", "Three Pane", "Keyboard First", "Dark Mode"},
			PromptTitle:    "Three-Pane API Review Workspace Prompt",
			TargetTool:     "Cursor / Claude",
			PromptText: `Build a three-pane API contract review workspace in Vue 3, Pinia, and Tailwind CSS.

Panes:
1. Endpoint tree navigator (collapsible with aria-expanded, filterable by HTTP method and breaking-change flag).
2. Central schema diff viewer comparing base vs proposed JSON responses with line numbers and keyboard jump shortcuts (J / K).
3. Right review checklist panel allowing reviewers to log concrete schema comments and approve a revision.

Responsive behavior:
- Desktop (>= 1100px): 3 resizable panes.
- Tablet (700px - 1099px): collapsible left drawer + 2 main panes.
- Mobile (< 700px): segmented tab switcher between Endpoints, Diff, and Review Notes with 44px minimum touch targets.`,
			Variant: 4,
		},
		{
			CategoryName:   "Mobile Application",
			CategoryDesc:   "Thumb-zone mobile flows, bottom-sheet interactions, and offline-resilient field interfaces.",
			PortalGeometry: "cylinder",
			CoordCode:      "ORB-06",
			Title:          "Field Audio Recorder & Marker Sheet",
			Summary:        "Thumb-reachable mobile interface placing waveform scrubbing, timestamp markers, and clip export inside the lower interaction zone.",
			SourceURL:      "",
			Tags:           []string{"Mobile UI", "Thumb Zone", "Audio Tool", "Responsive"},
			PromptTitle:    "Thumb-First Mobile Recorder Layout Prompt",
			TargetTool:     "v0 / Claude / Gemini",
			PromptText: `Build a mobile-first field audio recorder web interface in Vue 3 and Tailwind CSS using dynamic viewport height (min-h-dvh) and safe-area padding.

Layout from top to bottom:
- Compact header showing storage remaining and current project folder selector.
- High-contrast canvas waveform timeline supporting both pointer drag and Left/Right arrow key scrubbing.
- Scrollable timestamped marker list where each marker row has a 48px tap height to jump or rename.
- Fixed bottom control dock (with matching bottom scroll padding on the marker list so no item is covered) containing Record/Pause, Drop Marker, and Export WAV actions.`,
			Variant: 3,
		},
		{
			CategoryName:   "Finance",
			CategoryDesc:   "Treasury ledgers, multi-currency reconciliation tables, and audit-ready cashflow schedules.",
			PortalGeometry: "octahedron",
			CoordCode:      "ORB-07",
			Title:          "Multi-Currency Invoice Reconciliation Ledger",
			Summary:        "Tabular accounting workspace with tabular-nums alignment, currency filter chips, and side-by-side bank statement matching.",
			SourceURL:      "https://themeforest.net",
			Tags:           []string{"Ledger", "Tabular Nums", "Finance", "Data Table"},
			PromptTitle:    "Invoice Reconciliation Ledger UI Prompt",
			TargetTool:     "Cursor / Claude",
			PromptText: `Create an invoice reconciliation ledger view in Vue 3, TypeScript, and Tailwind CSS.

Key requirements:
1. Enforce font-variant-numeric: tabular-nums on all monetary columns, exchange rates, and settlement dates.
2. Top filter bar with search by counterparty, currency toggle (USD, EUR, IDR, SGD), and match status (Unmatched, Partial, Reconciled) paired with clear text badges rather than color dots alone.
3. Split inspection drawer opening on row selection to match a bank transaction line against one or more open invoices, showing remaining variance in real time.`,
			Variant: 0,
		},
		{
			CategoryName:   "Education",
			CategoryDesc:   "Interactive lesson workbooks, split syllabus readers, and live sandbox learning environments.",
			PortalGeometry: "dodecahedron",
			CoordCode:      "ORB-08",
			Title:          "Interactive Shader Math Workbook",
			Summary:        "Split lesson reader pairing step-by-step vector math explanations on the left with a live uniform slider canvas on the right.",
			SourceURL:      "",
			Tags:           []string{"Workbook", "Interactive", "Split Reader", "WebGL"},
			PromptTitle:    "Interactive Split Lesson Workbook Prompt",
			TargetTool:     "Gemini / Claude / Cursor",
			PromptText: `Build an interactive technical workbook lesson screen in Vue 3 and Tailwind CSS.

Composition:
- Left column (prose max-w-prose): structured lesson chapters with clear heading hierarchy (h1 -> h2 -> h3), inline parameter buttons that highlight corresponding variables, and a collapsible chapter outline drawer.
- Right column: live interactive canvas preview paired with labeled range sliders (<label for> + numeric readout) for frequency, amplitude, and phase, plus a "Pause Animation" toggle button that also respects prefers-reduced-motion.`,
			Variant: 2,
		},
		{
			CategoryName:   "Healthcare",
			CategoryDesc:   "Clinical ward schedules, high-legibility lab result timelines, and medication verification forms.",
			PortalGeometry: "icosahedron",
			CoordCode:      "ORB-09",
			Title:          "Outpatient Lab Result Longitudinal Sheet",
			Summary:        "High-contrast clinical lab review sheet highlighting out-of-range biomarkers with explicit reference intervals and clinician sign-off.",
			SourceURL:      "",
			Tags:           []string{"High Contrast", "Clinical", "Accessibility", "Timeline"},
			PromptTitle:    "Clinical Lab Longitudinal Review Prompt",
			TargetTool:     "Claude / Cursor",
			PromptText: `Create an outpatient laboratory result review interface in Vue 3 and Tailwind CSS optimized for high legibility and WCAG AA contrast.

Design rules:
- Patient context header pinned calmly with Patient ID placeholder, collection date, ordering clinic, and print-friendly layout styles.
- Biomarker comparison grid showing Test Name, Reference Interval, Previous 3 Draw Values, Current Value, and an explicit flag label ("HIGH", "LOW", or "WITHIN RANGE") with icon + border distinction so flags never rely on red/green hue alone.
- Action bar at the bottom of the review panel to record follow-up notes with form validation and keyboard submit feedback.`,
			Variant: 0,
		},
		{
			CategoryName:   "AI Application",
			CategoryDesc:   "Prompt comparison studios, structured extraction schemas, and human-in-the-loop evaluation queues.",
			PortalGeometry: "torus",
			CoordCode:      "ORB-10",
			Title:          "Side-by-Side Prompt Revision Evaluator",
			Summary:        "Prompt engineering workbench comparing two system prompt drafts across fixed test fixtures with verbatim copy and diff inspection.",
			SourceURL:      "https://dribbble.com",
			Tags:           []string{"Prompt Studio", "Evaluation", "Workbench", "Monospace"},
			PromptTitle:    "Side-by-Side Prompt Evaluation Workbench Prompt",
			TargetTool:     "Cursor / Claude / Gemini",
			PromptText: `Build a prompt revision evaluation workbench in Vue 3, TypeScript, and Tailwind CSS.

Layout:
1. Top toolbar with Fixture Dataset selector, Run Comparison button (showing explicit loading progress), and Export JSON Report action.
2. Side-by-side prompt editors (Baseline Prompt A vs Candidate Prompt B) preserving exact indentation and line breaks in monospace textareas with visible <label> elements.
3. Fixture output matrix below comparing structured outputs row by row, with explicit PASS / NEEDS REVIEW toggle buttons and one-click "Copy Candidate Prompt" with toast confirmation.`,
			Variant: 4,
		},
	}

	if err := seedDefaultCategories(db, items); err != nil {
		return err
	}

	if strings.ToLower(strings.TrimSpace(os.Getenv("SEED_SAMPLE_INSPIRATIONS"))) != "true" {
		return nil
	}

	for _, item := range items {
		catSlug := utils.Slugify(item.CategoryName)
		var cat models.Category
		if err := db.Where("slug = ?", catSlug).First(&cat).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			return fmt.Errorf("find category %s: %w", item.CategoryName, err)
		}

		insSlug := utils.Slugify(item.Title)
		var existing models.Inspiration
		if err := db.Where("slug = ?", insSlug).First(&existing).Error; err == nil {
			continue
		}

		fileName := fmt.Sprintf("seed-%s.png", catSlug)
		fileSize, err := EnsureWireframePNG(uploadDir, fileName, item.Variant)
		if err != nil {
			return fmt.Errorf("generate seed wireframe %s: %w", fileName, err)
		}

		var tags []models.Tag
		for _, tName := range item.Tags {
			tSlug := utils.Slugify(tName)
			if tSlug == "" {
				continue
			}
			var tag models.Tag
			if err := db.Where("slug = ?", tSlug).First(&tag).Error; err != nil {
				tag = models.Tag{Name: tName, Slug: tSlug}
				if err := db.Create(&tag).Error; err != nil {
					return err
				}
			}
			tags = append(tags, tag)
		}

		ins := models.Inspiration{
			CategoryID:  cat.ID,
			Title:       item.Title,
			Slug:        insSlug,
			Description: item.Summary,
			SourceURL:   item.SourceURL,
			Status:      "published",
			Images: []models.InspirationImage{
				{
					FilePath:  "/uploads/" + fileName,
					FileName:  fileName,
					MimeType:  "image/png",
					FileSize:  fileSize,
					Width:     1280,
					Height:    800,
					SortOrder: 0,
					IsCover:   true,
				},
			},
			Prompts: []models.Prompt{
				{
					Title:      item.PromptTitle,
					PromptText: item.PromptText,
					TargetTool: item.TargetTool,
					IsPrimary:  true,
					SortOrder:  0,
				},
			},
			Tags: tags,
		}
		if err := db.Create(&ins).Error; err != nil {
			return fmt.Errorf("seed inspiration %s: %w", item.Title, err)
		}
	}

	return nil
}

// seedDefaultCategories only fills an empty table. Running it on every startup would
// restore categories an admin deleted, and break startup when only a slug was changed.
func seedDefaultCategories(db *gorm.DB, items []seedItem) error {
	var total int64
	if err := db.Model(&models.Category{}).Count(&total).Error; err != nil {
		return fmt.Errorf("count categories: %w", err)
	}
	if total > 0 {
		return nil
	}

	return db.Transaction(func(tx *gorm.DB) error {
		for idx, item := range items {
			cat := models.Category{
				Name:           item.CategoryName,
				Slug:           utils.Slugify(item.CategoryName),
				Description:    item.CategoryDesc,
				PortalGeometry: item.PortalGeometry,
				CoordinateCode: item.CoordCode,
				OrbitIndex:     idx,
				IsActive:       true,
			}
			if err := tx.Create(&cat).Error; err != nil {
				return fmt.Errorf("seed category %s: %w", item.CategoryName, err)
			}
		}
		return nil
	})
}
