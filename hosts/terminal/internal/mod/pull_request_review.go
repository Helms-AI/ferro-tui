package mod

import _ "embed"

//go:embed pull_request_review.json
var pullRequestReviewSource string

var bundledReview = bundledForm("Pull request review", pullRequestReviewSource)

// PullRequestReviewTemplate returns a local draft that renders an agent review brief.
func PullRequestReviewTemplate() (Manifest, error) { return bundledReview() }
