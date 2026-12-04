package media

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// Some compatible responses encode a numeric person ID as a JSON number.
// Keep its exact digits, including IDs larger than JavaScript's safe integer.
func (p *rawPersonDTO) UnmarshalJSON(data []byte) error {
	type fields rawPersonDTO
	var wire struct {
		fields
		ID json.RawMessage `json:"Id"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	*p = rawPersonDTO(wire.fields)
	if len(wire.ID) != 0 && json.Unmarshal(wire.ID, &p.ID) != nil {
		if _, err := strconv.ParseUint(string(wire.ID), 10, 64); err == nil {
			p.ID = string(wire.ID)
		}
	}
	p.Name, p.ID = strings.TrimSpace(p.Name), strings.TrimSpace(p.ID)
	p.Type, p.Role = strings.TrimSpace(p.Type), strings.TrimSpace(p.Role)
	return nil
}

func appendCast(people, parent []rawPersonDTO) []rawPersonDTO {
	for _, person := range parent {
		if strings.EqualFold(person.Type, "Actor") {
			people = append(people, person)
		}
	}
	return people
}

func (c *Client) GetItemCredits(ctx context.Context, ep Endpoint, itemID, seasonID, seriesID string) ([]PersonInfo, error) {
	itemID, seasonID, seriesID = strings.TrimSpace(itemID), strings.TrimSpace(seasonID), strings.TrimSpace(seriesID)
	if itemID == "" || strings.Contains(itemID+seasonID+seriesID, ",") {
		return nil, errors.New("演职员条目 ID 无效")
	}
	raw := rawItemDTO{ID: itemID, SeasonID: seasonID, SeriesID: seriesID}
	if err := c.fillItemCredits(ctx, ep, &raw, itemID, true); err != nil {
		return nil, err
	}
	return mapPeople(ep.ServerID, raw.People), nil
}

func (c *Client) fillItemCredits(ctx context.Context, ep Endpoint, raw *rawItemDTO, itemID string, includeSelf bool) error {
	var ids []string
	if includeSelf {
		ids = append(ids, itemID)
	}
	for _, id := range []string{raw.SeasonID, raw.SeriesID} {
		if id != "" && id != itemID && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	q := url.Values{"Ids": {strings.Join(ids, ",")}, "Fields": {"People"}, "Limit": {strconv.Itoa(len(ids))}, "EnableImageTypes": {"Primary,Logo"}}
	var projected itemsDTO
	if err := c.userItemsQuery(ctx, ep, q, &projected); err != nil {
		return err
	}
	var season, series []rawPersonDTO
	for _, item := range projected.Items {
		switch item.ID {
		case itemID:
			if includeSelf {
				raw.People = item.People
			}
		case raw.SeriesID:
			series = item.People
			if tag := item.ImageTags["Logo"]; tag != "" {
				raw.SeriesLogoImageTag = tag
			}
		case raw.SeasonID:
			season = item.People
		}
	}
	raw.People = appendCast(raw.People, season)
	raw.People = appendCast(raw.People, series)
	return nil
}

func mapPeople(serverID string, credits []rawPersonDTO) []PersonInfo {
	// Only connect an incomplete credit by name when the combined credits
	// identify one person. Keep distinct IDs for actors with the same name.
	idsByName := make(map[string]string)
	for _, p := range credits {
		if p.ID != "" && p.Name != "" {
			if id, seen := idsByName[p.Name]; seen && id != p.ID {
				idsByName[p.Name] = ""
			} else {
				idsByName[p.Name] = p.ID
			}
		}
	}
	result := make([]PersonInfo, 0, len(credits))
	seen := make(map[[4]string]int)
	for _, p := range credits {
		if p.Name == "" {
			continue
		}
		if p.ID == "" {
			p.ID = idsByName[p.Name]
		}
		key := [4]string{p.ID, "", strings.ToLower(p.Type), p.Role}
		if p.ID == "" {
			key[1] = p.Name
		}
		index, exists := seen[key]
		if !exists {
			index = len(result)
			seen[key] = index
			result = append(result, PersonInfo{ID: p.ID, Name: p.Name, Type: p.Type, Role: p.Role})
		}
		if result[index].PrimaryImageURL == "" && p.PrimaryImageTag != "" && p.ID != "" {
			result[index].PrimaryImageURL = artworkURL(serverID, p.ID, "primary", p.PrimaryImageTag, 320)
		}
	}
	return result
}

// GetPersonItemsByName uses the documented Person filter for name-only credits.
// Servers may group namesakes when they expose no person ID.
func (c *Client) GetPersonItemsByName(ctx context.Context, ep Endpoint, name string, limit int) ([]MediaItem, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("服务器未提供人员名称")
	}
	return c.personWorks(ctx, ep, "Person", name, limit)
}

func (c *Client) personWorks(ctx context.Context, ep Endpoint, filter, value string, limit int) ([]MediaItem, error) {
	if limit <= 0 {
		limit = 40
	}
	q := url.Values{"Recursive": {"true"}, filter: {value}, "Limit": {strconv.Itoa(min(limit, 100))},
		"Fields": {defaultItemFields}, "IncludeItemTypes": {"Movie,Series,Episode"}}
	var items itemsDTO
	if err := c.userItemsQuery(ctx, ep, q, &items); err != nil {
		return nil, err
	}
	return c.mapItems(ep, items.Items), nil
}

// Both Emby item routes accept the same filters and can be scoped to the current user.
func (c *Client) userItemsQuery(ctx context.Context, ep Endpoint, q url.Values, out *itemsDTO) error {
	err := c.apiGet(ctx, ep, "/Users/"+url.PathEscape(ep.UserID)+"/Items", q, out)
	if !missingRoute(err) {
		return err
	}
	q.Set("UserId", ep.UserID)
	return c.apiGet(ctx, ep, "/Items", q, out)
}
