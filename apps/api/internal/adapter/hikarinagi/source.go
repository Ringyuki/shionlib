package hikarinagi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strconv"

	"github.com/Ringyuki/shionlib/apps/api/internal/catalog"
)

var resourceTypes = map[catalog.Entity]string{
	catalog.EntityGame:      "GALGAME",
	catalog.EntityDeveloper: "PRODUCER",
	catalog.EntityCharacter: "CHARACTER",
}

var resourceEntities = map[string]catalog.Entity{
	"GALGAME":   catalog.EntityGame,
	"PRODUCER":  catalog.EntityDeveloper,
	"CHARACTER": catalog.EntityCharacter,
}

type Source struct {
	client *Client
}

func NewSource(client *Client) *Source {
	return &Source{client: client}
}

func (s *Source) Name() string {
	return catalog.SourceHikarinagi
}

func (s *Source) Game(ctx context.Context, externalID string) (catalog.GameSnapshot, error) {
	id, err := numericID(externalID)
	if err != nil {
		return catalog.GameSnapshot{}, err
	}
	base := "/galgames/" + id
	var line galgameLineDTO
	if err := s.client.get(ctx, base, nil, &line.galgameDTO); err != nil {
		return catalog.GameSnapshot{}, err
	}
	if line.Releases, err = list[releaseDTO](ctx, s.client, base+"/releases"); err != nil {
		return catalog.GameSnapshot{}, err
	}
	if line.Credits, err = list[creditDTO](ctx, s.client, base+"/credits"); err != nil {
		return catalog.GameSnapshot{}, err
	}
	if line.Characters, err = list[castDTO](ctx, s.client, base+"/characters"); err != nil {
		return catalog.GameSnapshot{}, err
	}
	if line.Relations, err = list[relationDTO](ctx, s.client, base+"/relations"); err != nil {
		return catalog.GameSnapshot{}, err
	}
	return toGameSnapshot(line), nil
}

func (s *Source) Developer(ctx context.Context, externalID string) (catalog.DeveloperSnapshot, error) {
	id, err := numericID(externalID)
	if err != nil {
		return catalog.DeveloperSnapshot{}, err
	}
	var detail producerDTO
	if err := s.client.get(ctx, "/producers/"+id, nil, &detail); err != nil {
		return catalog.DeveloperSnapshot{}, err
	}
	return toDeveloperSnapshot(detail), nil
}

func (s *Source) Character(ctx context.Context, externalID string) (catalog.CharacterSnapshot, error) {
	id, err := numericID(externalID)
	if err != nil {
		return catalog.CharacterSnapshot{}, err
	}
	var detail characterDTO
	if err := s.client.get(ctx, "/characters/"+id, nil, &detail); err != nil {
		return catalog.CharacterSnapshot{}, err
	}
	return toCharacterSnapshot(detail), nil
}

func (s *Source) Search(ctx context.Context, entity catalog.Entity, query string, page, size int) ([]catalog.SearchHit, int, error) {
	kind, ok := resourceTypes[entity]
	if !ok {
		return nil, 0, fmt.Errorf("hikarinagi search: unsupported entity %q", entity)
	}
	params := url.Values{
		"q":         {query},
		"types":     {kind},
		"page":      {strconv.Itoa(page)},
		"page_size": {strconv.Itoa(size)},
	}
	var result searchPageDTO
	if err := s.client.get(ctx, "/search", params, &result); err != nil {
		return nil, 0, err
	}
	hits := make([]catalog.SearchHit, 0, len(result.Items))
	for _, item := range result.Items {
		if item.Type == kind {
			hits = append(hits, toSearchHit(item))
		}
	}
	return hits, result.Meta.TotalItems, nil
}

func (s *Source) Changes(ctx context.Context, cursor string, limit int) (catalog.ChangeBatch, error) {
	params := url.Values{"limit": {strconv.Itoa(limit)}}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	var result changesDTO
	if err := s.client.get(ctx, "/catalog/changes", params, &result); err != nil {
		return catalog.ChangeBatch{}, err
	}
	batch := catalog.ChangeBatch{Cursor: result.Cursor, HasMore: result.HasMore}
	for _, item := range result.Items {
		entity, ok := resourceEntities[item.Type]
		if !ok {
			continue
		}
		change := catalog.Change{Entity: entity, ExternalID: itoa(item.ResourceID), Kind: catalog.ChangeKind(item.Kind)}
		if item.MergedInto != nil {
			change.MergedInto = itoa(*item.MergedInto)
		}
		batch.Changes = append(batch.Changes, change)
	}
	return batch, nil
}

func (s *Source) Snapshot(ctx context.Context) (catalog.Snapshot, error) {
	manifest, err := s.manifest(ctx)
	if err != nil {
		return catalog.Snapshot{}, err
	}
	return catalog.Snapshot{Cursor: manifest.Cursor, TakenAt: manifest.CreatedAt}, nil
}

func (s *Source) SnapshotEntries(ctx context.Context, entity catalog.Entity, read func(catalog.Entry) error) error {
	kind, ok := resourceTypes[entity]
	if !ok {
		return fmt.Errorf("hikarinagi snapshot: unsupported entity %q", entity)
	}
	manifest, err := s.manifest(ctx)
	if err != nil {
		return err
	}
	listed := slices.IndexFunc(manifest.Files, func(file snapshotFileDTO) bool { return file.Type == kind })
	if listed < 0 {
		return fmt.Errorf("hikarinagi snapshot: no %s file", kind)
	}
	file := manifest.Files[listed]
	return s.client.download(ctx, file.URL, func(content io.Reader) error {
		lines := json.NewDecoder(content)
		for count := 0; ; count++ {
			entry, err := nextEntry(lines, entity)
			if errors.Is(err, io.EOF) {
				if count != file.Count {
					return fmt.Errorf("hikarinagi snapshot file: %d of %d %s entries", count, file.Count, kind)
				}
				return nil
			}
			if err != nil {
				return fmt.Errorf("hikarinagi snapshot file: decode: %w", err)
			}
			if err := read(entry); err != nil {
				return err
			}
		}
	})
}

func (s *Source) manifest(ctx context.Context) (snapshotDTO, error) {
	var manifest snapshotDTO
	if err := s.client.get(ctx, "/catalog/snapshot", nil, &manifest); err != nil {
		return snapshotDTO{}, fmt.Errorf("hikarinagi snapshot: %w", err)
	}
	return manifest, nil
}

func nextEntry(lines *json.Decoder, entity catalog.Entity) (catalog.Entry, error) {
	switch entity {
	case catalog.EntityGame:
		var line galgameLineDTO
		if err := lines.Decode(&line); err != nil {
			return catalog.Entry{}, err
		}
		return catalog.GameEntry(toGameSnapshot(line)), nil
	case catalog.EntityDeveloper:
		var line producerDTO
		if err := lines.Decode(&line); err != nil {
			return catalog.Entry{}, err
		}
		return catalog.DeveloperEntry(toDeveloperSnapshot(line)), nil
	default:
		var line characterDTO
		if err := lines.Decode(&line); err != nil {
			return catalog.Entry{}, err
		}
		return catalog.CharacterEntry(toCharacterSnapshot(line)), nil
	}
}

func list[T any](ctx context.Context, client *Client, path string) ([]T, error) {
	var result listDTO[T]
	if err := client.get(ctx, path, nil, &result); err != nil {
		return nil, err
	}
	return result.Items, nil
}

func numericID(externalID string) (string, error) {
	id, err := strconv.Atoi(externalID)
	if err != nil || id <= 0 {
		return "", catalog.ErrNotFound
	}
	return strconv.Itoa(id), nil
}
