package room

import (
	"strings"

	"github.com/Kamalpreet-singh007/go-chat/internals/domain"
)

func ValidateRoom(r *domain.CreateRoomRequest) map[string]string {
	faults := make(map[string]string)

	name := strings.TrimSpace(r.Name)
	if name == "" {
		faults["name"] = "Name is required"
	} else if len(name) > 50 {
		faults["name"] = "Name must be 50 characters or less"
	}

	if !r.IsDM && strings.TrimSpace(r.Description) == "" {
		faults["description"] = "Description is required"
	}

	if r.AgeLimit < 0 || r.AgeLimit > 120 {
		faults["age_limit"] = "Select a valid Age Limit"
	}

	if r.IsDM {
		if r.MemberLimit != 2 {
			faults["member_limit"] = "Direct Messages must have exactly 2 members"
		}
	} else if r.MemberLimit < 2 || r.MemberLimit > 500 {
		faults["member_limit"] = "Member limit must be between 2 and 500"
	}

	return faults
}
