package goheadless

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

const (
	maxModuleDependencyCount = 256
	maxModuleDependencyDepth = 64
)

// loadStaticModuleDependencies fetches the static dependency graph rooted at a
// successfully fetched module script. Requests are sequential and depth-first:
// this preserves deterministic observer ordering and makes cancellation visible
// before another dependency is issued. Responses remain owned by the navigation
// candidate and share its byte budget.
func (p *Page) loadStaticModuleDependencies(
	ctx context.Context,
	rootSource string,
	rootURL *url.URL,
	navigationSeq uint64,
	candidate *navigationCandidate,
) error {
	if ctx == nil {
		return errors.New("goheadless: module dependency context must not be nil")
	}
	if rootURL == nil {
		return errors.New("goheadless: module dependency root URL must not be nil")
	}
	if candidate == nil || candidate.budget == nil {
		return errors.New("goheadless: module dependency navigation candidate is not initialized")
	}
	if candidate.moduleResources == nil {
		candidate.moduleResources = make(map[string]struct{})
	}
	candidate.moduleResources[stylesheetURLKey(rootURL)] = struct{}{}
	visited := candidate.moduleResources
	count := 0
	limit := p.pipeline.maxResourceBytes
	if limit <= 0 {
		limit = defaultMaxResourceBytes
	}
	var visit func(string, *url.URL, int) error
	visit = func(source string, referrer *url.URL, depth int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		specifiers, err := extractStaticModuleSpecifiers(source)
		if err != nil {
			candidate.resourceErrors = append(candidate.resourceErrors,
				fmt.Errorf("goheadless: scan module %s: %w", referrer.Redacted(), err))
			return nil
		}
		for _, specifier := range specifiers {
			if err := ctx.Err(); err != nil {
				return err
			}
			resolved, resolveErr := resolveModuleSpecifier(referrer, specifier)
			if resolveErr != nil {
				candidate.resourceErrors = append(candidate.resourceErrors,
					fmt.Errorf("goheadless: resolve module dependency from %s: %w", referrer.Redacted(), resolveErr))
				continue
			}
			key := stylesheetURLKey(resolved)
			if _, exists := visited[key]; exists {
				continue
			}
			if depth >= maxModuleDependencyDepth {
				candidate.resourceErrors = append(candidate.resourceErrors,
					fmt.Errorf("goheadless: module dependency depth exceeds limit %d at %s", maxModuleDependencyDepth, resolved.Redacted()))
				continue
			}
			count++
			if count > maxModuleDependencyCount {
				candidate.resourceErrors = append(candidate.resourceErrors,
					fmt.Errorf("goheadless: module dependency count exceeds limit %d", maxModuleDependencyCount))
				return nil
			}
			visited[key] = struct{}{}
			request := ResourceRequest{
				URL: cloneURL(resolved), Kind: ResourceKindModuleScript,
				Initiator: "module-import", Method: http.MethodGet,
				Header: http.Header{"Accept": []string{"text/javascript,application/javascript,*/*;q=0.1"}},
			}
			loaded, fetchErr := fetchResource(ctx, p.pipeline.fetcher, request, limit, candidate.budget)
			if fetchErr != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				candidate.resourceErrors = append(candidate.resourceErrors,
					fmt.Errorf("goheadless: load module dependency %s: %w", resolved.Redacted(), fetchErr))
				continue
			}
			if loaded == nil {
				candidate.resourceErrors = append(candidate.resourceErrors,
					fmt.Errorf("goheadless: load module dependency %s: resource loader returned an empty response", resolved.Redacted()))
				continue
			}
			candidate.loadedResources = append(candidate.loadedResources, loaded)
			observerRequest := &http.Request{Method: http.MethodGet, URL: cloneURL(resolved), Header: request.Header.Clone()}
			response := resourceHTTPResponseSnapshot(loaded)
			observerRequest = resourceObserverRequest(observerRequest, response, loaded.ResponseRequestMetadataComplete)
			response.Request = observerRequest
			p.notifyRequest(observerRequest, response, loaded.Body, navigationSeq)
			if err := ctx.Err(); err != nil {
				return err
			}
			if loaded.StatusCode < http.StatusOK || loaded.StatusCode >= http.StatusMultipleChoices {
				diagnosticURL := resolved
				if loaded.FinalURL != nil {
					diagnosticURL = loaded.FinalURL
				}
				candidate.resourceErrors = append(candidate.resourceErrors,
					fmt.Errorf("goheadless: load module dependency %s: unexpected HTTP status %d", diagnosticURL.Redacted(), loaded.StatusCode))
				continue
			}
			finalURL := loaded.FinalURL
			if finalURL == nil {
				finalURL = resolved
			}
			if finalKey := stylesheetURLKey(finalURL); finalKey != key {
				if _, exists := visited[finalKey]; exists {
					continue
				}
				visited[finalKey] = struct{}{}
			}
			if err := visit(string(loaded.Body), finalURL, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	return visit(rootSource, rootURL, 0)
}
