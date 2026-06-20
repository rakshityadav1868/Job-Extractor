package parser

import (
	"strings"
	"testing"

	"github.com/rakshityadav1868/Job-Extractor/internal/models"
)

func TestParseYCJobs(t *testing.T) {
	mockHTML := `
<!DOCTYPE html>
<html>
<body>
  <div class="mb-1 flex flex-col flex-nowrap items-start justify-between gap-y-2 md:flex-row md:items-center md:gap-y-0">
    <div class="flex flex-col justify-start gap-x-2 gap-y-2 md:flex-row">
      <div class="flex shrink-0 flex-row items-center gap-x-2">
        <a href="/companies/method-financial" class="shrink-0 md:mr-5" target="_blank">
          <img src="logo.png" alt=""/>
        </a>
        <div class="flex flex-col gap-y-0.5 md:hidden">
          <span class="block font-bold md:inline">Method Financial (S19)</span>
        </div>
      </div>
      <div class="flex flex-col items-start gap-y-1 md:gap-y-0 md:text-left">
        <a class="hidden justify-start leading-loose md:block" href="/companies/method-financial" target="_blank">
          <span class="block font-bold md:inline">Method Financial (S19)</span>
          <span class="hidden px-1.5 text-xs text-gray-500 md:inline">•</span>
          <span class="text-gray-700 md:mr-2">Financial connectivity API</span>
        </a>
        <a href="/companies/method-financial/jobs/XQmFunZ-senior-software-engineer" target="_blank" class="text-sm font-semibold text-linkColor">Senior Software Engineer</a>
        <div class="flex flex-wrap items-center gap-x-1 text-sm md:text-base">
          <div class="whitespace-nowrap">Full-time</div>
          <div class="px-0.5 text-xs">•</div>
          <div class="whitespace-nowrap">Engineering</div>
          <div class="px-0.5 text-xs">•</div>
          <div class="whitespace-nowrap">Full stack</div>
          <div class="px-0.5 text-xs">•</div>
          <div class="break-all md:break-normal">New York, NY, US</div>
        </div>
      </div>
    </div>
  </div>

  <div class="mb-1 flex flex-col flex-nowrap items-start justify-between gap-y-2 md:flex-row md:items-center md:gap-y-0">
    <div class="flex flex-col justify-start gap-x-2 gap-y-2 md:flex-row">
      <div class="flex shrink-0 flex-row items-center gap-x-2">
        <a href="/companies/encord" class="shrink-0 md:mr-5" target="_blank">
          <img src="logo2.png" alt=""/>
        </a>
      </div>
      <div class="flex flex-col items-start gap-y-1 md:gap-y-0 md:text-left">
        <a class="hidden justify-start leading-loose md:block" href="/companies/encord" target="_blank">
          <span class="block font-bold md:inline">Encord (W21)</span>
        </a>
        <a href="/companies/encord/jobs/ycUS52d-full-stack-engineer" target="_blank" class="text-sm font-semibold text-linkColor">Full-Stack Engineer</a>
        <div class="flex flex-wrap items-center gap-x-1 text-sm md:text-base">
          <div class="whitespace-nowrap">Full-time</div>
          <div class="px-0.5 text-xs">•</div>
          <div class="break-all md:break-normal">London</div>
        </div>
      </div>
    </div>
  </div>
</body>
</html>
`

	jobs, err := ParseYCJobs(strings.NewReader(mockHTML))
	if err != nil {
		t.Fatalf("ParseYCJobs failed: %v", err)
	}

	if len(jobs) != 2 {
		t.Fatalf("Expected 2 jobs parsed, got %d", len(jobs))
	}

	// Verify Method Financial
	j1 := jobs[0]
	if j1.Company != "Method Financial" {
		t.Errorf("Expected Company %q, got %q", "Method Financial", j1.Company)
	}
	if j1.Title != "Senior Software Engineer" {
		t.Errorf("Expected Title %q, got %q", "Senior Software Engineer", j1.Title)
	}
	if j1.Location != "New York, NY, US" {
		t.Errorf("Expected Location %q, got %q", "New York, NY, US", j1.Location)
	}
	if j1.JobURL != "https://www.ycombinator.com/companies/method-financial/jobs/XQmFunZ-senior-software-engineer" {
		t.Errorf("Expected JobURL %q, got %q", "https://www.ycombinator.com/companies/method-financial/jobs/XQmFunZ-senior-software-engineer", j1.JobURL)
	}
	if j1.CompanyURL != "https://www.ycombinator.com/companies/method-financial" {
		t.Errorf("Expected CompanyURL %q, got %q", "https://www.ycombinator.com/companies/method-financial", j1.CompanyURL)
	}
	if j1.Source != "YC Jobs" {
		t.Errorf("Expected Source %q, got %q", "YC Jobs", j1.Source)
	}
	if j1.AppliedStatus != models.StatusNotApplied {
		t.Errorf("Expected AppliedStatus %q, got %q", models.StatusNotApplied, j1.AppliedStatus)
	}

	// Verify Encord
	j2 := jobs[1]
	if j2.Company != "Encord" {
		t.Errorf("Expected Company %q, got %q", "Encord", j2.Company)
	}
	if j2.Title != "Full-Stack Engineer" {
		t.Errorf("Expected Title %q, got %q", "Full-Stack Engineer", j2.Title)
	}
	if j2.Location != "London" {
		t.Errorf("Expected Location %q, got %q", "London", j2.Location)
	}
	if j2.JobURL != "https://www.ycombinator.com/jobs/ycUS52d-full-stack-engineer" && j2.JobURL != "https://www.ycombinator.com/companies/encord/jobs/ycUS52d-full-stack-engineer" {
		t.Errorf("Unexpected JobURL: %q", j2.JobURL)
	}
}
