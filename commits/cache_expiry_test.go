package commits

import (
	"reflect"
	"testing"
	"time"

	"github.com/taigrr/gico/types"
)

func TestAggregateCacheKeys(t *testing.T) {
	const year = 2042
	authors := []string{"alice", "bob"}
	paths := []string{"/cache-keys/one", "/cache-keys/two"}
	wantFreq := types.Freq{3, 0, 7}
	wantCommits := [][]types.Commit{{{Hash: "first"}}, {}, {{Hash: "last"}}}
	CacheGraph(year, authors, paths, wantFreq)
	CacheRepos(year, authors, paths, wantCommits)
	cases := []struct {
		name           string
		year           int
		authors, paths []string
		hit            bool
	}{
		{"exact", year, authors, paths, true},
		{"reordered", year, []string{"bob", "alice"}, []string{paths[1], paths[0]}, true},
		{"different year", year + 1, authors, paths, false},
		{"different authors", year, []string{"carol"}, paths, false},
		{"different paths", year, authors, []string{"/cache-keys/other"}, false},
		{"all authors", year, nil, paths, false},
		{"no paths", year, authors, nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			freq, hit := GetCachedGraph(tc.year, tc.authors, tc.paths)
			if hit != tc.hit || (hit && !reflect.DeepEqual(freq, wantFreq)) {
				t.Errorf("graph = %v, %v; want hit %v and payload %v", freq, hit, tc.hit, wantFreq)
			}
			commits, hit := GetCachedRepos(tc.year, tc.authors, tc.paths)
			if hit != tc.hit || (hit && !reflect.DeepEqual(commits, wantCommits)) {
				t.Errorf("commits = %v, %v; want hit %v and payload %v", commits, hit, tc.hit, wantCommits)
			}
		})
	}
}

// Seed timestamps directly so expiration checks need neither sleeps nor a fake clock.
// Stay well away from the fifteen-minute boundary to avoid timing-dependent results.
func TestAggregateCacheExpiration(t *testing.T) {
	const year = 2043
	authors := []string{"expiry-author"}
	wantFreq := types.Freq{2, 5}
	wantCommits := [][]types.Commit{{{Hash: "expiry-commit"}}}
	for _, tc := range []struct {
		name string
		age  time.Duration
		hit  bool
	}{
		{"fresh", time.Minute, true},
		{"expired", 16 * time.Minute, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			paths := []string{"/cache-expiry/" + tc.name}
			authorKey, pathKey := hashSlice(authors), hashSlice(paths)
			created := time.Now().Add(-tc.age)
			mapTex.Lock()
			freqHashCache[year] = map[string]map[string]types.ExpFreq{
				authorKey: {pathKey: {YearFreq: wantFreq, Created: created}},
			}
			repoHashCache[year] = map[string]map[string]types.ExpRepos{
				authorKey: {pathKey: {Commits: wantCommits, Created: created}},
			}
			authorHashCache[pathKey] = types.ExpAuthors{Authors: authors, Created: created}
			mapTex.Unlock()
			t.Cleanup(func() {
				mapTex.Lock()
				defer mapTex.Unlock()
				delete(freqHashCache, year)
				delete(repoHashCache, year)
				delete(authorHashCache, pathKey)
			})
			freq, hit := GetCachedGraph(year, authors, paths)
			if hit != tc.hit || (hit && !reflect.DeepEqual(freq, wantFreq)) {
				t.Errorf("graph = %v, %v; want hit %v", freq, hit, tc.hit)
			}
			commits, hit := GetCachedRepos(year, authors, paths)
			if hit != tc.hit || (hit && !reflect.DeepEqual(commits, wantCommits)) {
				t.Errorf("commits = %v, %v; want hit %v", commits, hit, tc.hit)
			}
			cachedAuthors, hit := GetCachedReposAuthors(paths)
			if hit != tc.hit || (hit && !reflect.DeepEqual(cachedAuthors, authors)) {
				t.Errorf("authors = %v, %v; want hit %v", cachedAuthors, hit, tc.hit)
			}
		})
	}
}
