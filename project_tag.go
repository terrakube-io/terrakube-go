package terrakube

import "context"

// ProjectTag links a default workspace tag to a project on Terrakube 2.35.
// ID identifies the link, TagID the organization's tag.
type ProjectTag struct {
	ID      string   `jsonapi:"primary,project_tag"`
	TagID   string   `jsonapi:"attr,tagId"`
	Value   *string  `jsonapi:"attr,value,omitempty"`
	Project *Project `jsonapi:"relation,project,omitempty"`
}

// ListTags lists the default workspace tags of a project on Terrakube 2.35.
func (s *ProjectService) ListTags(ctx context.Context, organizationID, projectID string, opts *ListOptions) ([]*ProjectTag, error) {
	if err := validateID("organizationID", organizationID); err != nil {
		return nil, err
	}
	if err := validateID("projectID", projectID); err != nil {
		return nil, err
	}
	tags := crudService[ProjectTag]{client: s.client, paged: true, filterKey: "filter[project_tag]"}
	return tags.list(ctx, s.client.apiPath("organization", organizationID, "project", projectID, "projectTag"), opts)
}
