package workspace

import (
	"context"
	"fmt"
)

const (
	SodReviewCode = "review_code"
	SodApproveDoc = "approve_doc"
	SodTestPass   = "test_pass"
	SodTestFail   = "test_fail"
	SodSetDone    = "set_done"
)

func SodCheck(ctx context.Context, db DBTX, itemID, actorID, action string) error {
	var isDeveloper, isReviewer bool
	if err := db.QueryRow(ctx,
		`SELECT COALESCE(bool_or(role = 'developer'), false), COALESCE(bool_or(role = 'reviewer'), false)
		   FROM work_item_assignees WHERE item_id = $1 AND user_id = $2`,
		itemID, actorID,
	).Scan(&isDeveloper, &isReviewer); err != nil {
		return fmt.Errorf("workspace: sod: load roles: %w", err)
	}

	switch action {
	case SodReviewCode:
		if !isReviewer || isDeveloper {
			return ErrSoD
		}
	case SodApproveDoc:
		if !isReviewer {
			return ErrSoD
		}
		var authored bool
		if err := db.QueryRow(ctx,
			`SELECT EXISTS(
			   SELECT 1 FROM work_items w
			   JOIN content_versions cv ON cv.content_type = 'wiki_page' AND cv.content_id = w.doc_wiki_page_id
			  WHERE w.id = $1 AND cv.created_by = $2
			    AND cv.version > COALESCE(w.approved_doc_version, 0))`,
			itemID, actorID,
		).Scan(&authored); err != nil {
			return fmt.Errorf("workspace: sod: doc authorship: %w", err)
		}
		if authored {
			return ErrSoD
		}
	case SodTestPass, SodTestFail, SodSetDone:
		if isDeveloper {
			return ErrSoD
		}
	default:
		return fmt.Errorf("workspace: sod: unknown action %q", action)
	}
	return nil
}

func ValidateAssigneeRoles(in []AssigneeInput) error {
	dev := map[string]bool{}
	owners := 0
	for _, a := range in {
		switch a.Role {
		case AssigneeDeveloper:
			dev[a.UserID] = true
		case AssigneeOwner:
			owners++
		case AssigneeReviewer, AssigneeTester:
		default:
			return fmt.Errorf("%w: unknown assignee role %q", ErrInvalidInput, a.Role)
		}
	}
	if owners > 1 {
		return fmt.Errorf("%w: an item has exactly one owner", ErrInvalidInput)
	}
	for _, a := range in {
		if (a.Role == AssigneeReviewer || a.Role == AssigneeTester) && dev[a.UserID] {
			return ErrSoD
		}
	}
	return nil
}
