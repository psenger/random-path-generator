package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Helper function to create a temporary tile file for testing
func createTempTileFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	return path
}

// Helper function to compare grids
func gridsEqual(a, b [][]rune) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if len(a[i]) != len(b[i]) {
			return false
		}
		for j := range a[i] {
			if a[i][j] != b[i][j] {
				return false
			}
		}
	}
	return true
}

// =============================================================================
// Tests for loadMapFile
// =============================================================================

func TestLoadMapFile_ValidFile(t *testing.T) {
	dir := t.TempDir()
	content := `---
title: test-tile
path:
  - x: 0
    y: 1
    type: ENTRY
  - x: 2
    y: 1
    type: EXIT
size:
  - x: 3
    y: 3
---
...
●─○
...`
	path := createTempTileFile(t, dir, "test.md", content)

	meta, grid, err := loadMapFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if meta.Title != "test-tile" {
		t.Errorf("expected title 'test-tile', got '%s'", meta.Title)
	}

	if len(meta.Path) != 2 {
		t.Errorf("expected 2 path points, got %d", len(meta.Path))
	}

	if len(meta.Size) != 1 || meta.Size[0].X != 3 || meta.Size[0].Y != 3 {
		t.Errorf("expected size (3,3), got %+v", meta.Size)
	}

	if len(grid) != 3 {
		t.Errorf("expected 3 grid rows, got %d", len(grid))
	}
}

func TestLoadMapFile_NoFrontmatter(t *testing.T) {
	dir := t.TempDir()
	content := `Just some content without frontmatter`
	path := createTempTileFile(t, dir, "no-frontmatter.md", content)

	_, _, err := loadMapFile(path)
	if err == nil {
		t.Fatal("expected error for missing frontmatter")
	}
}

func TestLoadMapFile_InvalidYAML(t *testing.T) {
	dir := t.TempDir()
	content := `---
title: [invalid yaml
---
content`
	path := createTempTileFile(t, dir, "invalid-yaml.md", content)

	_, _, err := loadMapFile(path)
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestLoadMapFile_FileNotFound(t *testing.T) {
	_, _, err := loadMapFile("/nonexistent/path/file.md")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestLoadMapFile_NormalizesRowWidths(t *testing.T) {
	dir := t.TempDir()
	content := `---
title: test
path:
  - x: 0
    y: 0
    type: ENTRY
  - x: 4
    y: 0
    type: EXIT
size:
  - x: 5
    y: 3
---
12345
abc
xy`
	path := createTempTileFile(t, dir, "uneven.md", content)

	_, grid, err := loadMapFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// All rows should be normalized to width 5
	for i, row := range grid {
		if len(row) != 5 {
			t.Errorf("row %d: expected width 5, got %d", i, len(row))
		}
	}

	// Check padding
	if grid[1][3] != '.' || grid[1][4] != '.' {
		t.Error("expected row 1 to be padded with '.'")
	}
}

// =============================================================================
// Tests for extractTileInfo
// =============================================================================

func TestExtractTileInfo_Valid(t *testing.T) {
	meta := &TileMeta{
		Title: "test",
		Path: []PathPoint{
			{X: 0, Y: 1, Type: "ENTRY"},
			{X: 1, Y: 1, Type: "STRAIGHT"},
			{X: 2, Y: 1, Type: "EXIT"},
		},
		Size: []Size{{X: 3, Y: 3}},
	}
	grid := [][]rune{
		{'.', '.', '.'},
		{'●', '─', '○'},
		{'.', '.', '.'},
	}

	info, err := extractTileInfo("test.md", meta, grid)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if info.Name != "test.md" {
		t.Errorf("expected name 'test.md', got '%s'", info.Name)
	}
	if info.Entry.X != 0 || info.Entry.Y != 1 {
		t.Errorf("expected entry (0,1), got (%d,%d)", info.Entry.X, info.Entry.Y)
	}
	if info.Exit.X != 2 || info.Exit.Y != 1 {
		t.Errorf("expected exit (2,1), got (%d,%d)", info.Exit.X, info.Exit.Y)
	}
	if info.Width != 3 || info.Height != 3 {
		t.Errorf("expected size (3,3), got (%d,%d)", info.Width, info.Height)
	}

	// Verify full path is preserved
	if len(info.Path) != 3 {
		t.Errorf("expected 3 path points, got %d", len(info.Path))
	}
	if info.Path[0].Type != "ENTRY" || info.Path[1].Type != "STRAIGHT" || info.Path[2].Type != "EXIT" {
		t.Error("path types not preserved correctly")
	}
}

func TestExtractTileInfo_MissingSize(t *testing.T) {
	meta := &TileMeta{
		Title: "test",
		Path:  []PathPoint{{X: 0, Y: 0, Type: "ENTRY"}},
		Size:  []Size{},
	}

	_, err := extractTileInfo("test.md", meta, nil)
	if err == nil {
		t.Fatal("expected error for missing size")
	}
}

func TestExtractTileInfo_InvalidSize(t *testing.T) {
	meta := &TileMeta{
		Title: "test",
		Path:  []PathPoint{{X: 0, Y: 0, Type: "ENTRY"}},
		Size:  []Size{{X: 0, Y: 3}},
	}

	_, err := extractTileInfo("test.md", meta, nil)
	if err == nil {
		t.Fatal("expected error for invalid size")
	}
}

func TestExtractTileInfo_MissingPath(t *testing.T) {
	meta := &TileMeta{
		Title: "test",
		Path:  []PathPoint{},
		Size:  []Size{{X: 3, Y: 3}},
	}

	_, err := extractTileInfo("test.md", meta, nil)
	if err == nil {
		t.Fatal("expected error for missing path")
	}
}

func TestExtractTileInfo_NoEntry(t *testing.T) {
	meta := &TileMeta{
		Title: "test",
		Path:  []PathPoint{{X: 2, Y: 1, Type: "EXIT"}},
		Size:  []Size{{X: 3, Y: 3}},
	}

	_, err := extractTileInfo("test.md", meta, nil)
	if err == nil {
		t.Fatal("expected error for missing ENTRY")
	}
}

func TestExtractTileInfo_NoExit(t *testing.T) {
	meta := &TileMeta{
		Title: "test",
		Path:  []PathPoint{{X: 0, Y: 1, Type: "ENTRY"}},
		Size:  []Size{{X: 3, Y: 3}},
	}

	_, err := extractTileInfo("test.md", meta, nil)
	if err == nil {
		t.Fatal("expected error for missing EXIT")
	}
}

func TestExtractTileInfo_MultipleEntries(t *testing.T) {
	meta := &TileMeta{
		Title: "test",
		Path: []PathPoint{
			{X: 0, Y: 0, Type: "ENTRY"},
			{X: 0, Y: 1, Type: "ENTRY"},
			{X: 2, Y: 1, Type: "EXIT"},
		},
		Size: []Size{{X: 3, Y: 3}},
	}

	_, err := extractTileInfo("test.md", meta, nil)
	if err == nil {
		t.Fatal("expected error for multiple ENTRY points")
	}
}

func TestExtractTileInfo_MultipleExits(t *testing.T) {
	meta := &TileMeta{
		Title: "test",
		Path: []PathPoint{
			{X: 0, Y: 0, Type: "ENTRY"},
			{X: 2, Y: 0, Type: "EXIT"},
			{X: 2, Y: 1, Type: "EXIT"},
		},
		Size: []Size{{X: 3, Y: 3}},
	}

	_, err := extractTileInfo("test.md", meta, nil)
	if err == nil {
		t.Fatal("expected error for multiple EXIT points")
	}
}

func TestExtractTileInfo_EntryNotOnLeftEdge(t *testing.T) {
	meta := &TileMeta{
		Title: "test",
		Path: []PathPoint{
			{X: 1, Y: 1, Type: "ENTRY"},
			{X: 2, Y: 1, Type: "EXIT"},
		},
		Size: []Size{{X: 3, Y: 3}},
	}

	_, err := extractTileInfo("test.md", meta, nil)
	if err == nil {
		t.Fatal("expected error for ENTRY not on left edge")
	}
}

func TestExtractTileInfo_ExitNotOnRightEdge(t *testing.T) {
	meta := &TileMeta{
		Title: "test",
		Path: []PathPoint{
			{X: 0, Y: 1, Type: "ENTRY"},
			{X: 1, Y: 1, Type: "EXIT"},
		},
		Size: []Size{{X: 3, Y: 3}},
	}

	_, err := extractTileInfo("test.md", meta, nil)
	if err == nil {
		t.Fatal("expected error for EXIT not on right edge")
	}
}

// =============================================================================
// Tests for loadAllTiles
// =============================================================================

func TestLoadAllTiles_ValidDirectory(t *testing.T) {
	dir := t.TempDir()

	// Create valid tile
	content := `---
title: valid-tile
path:
  - x: 0
    y: 1
    type: ENTRY
  - x: 2
    y: 1
    type: EXIT
size:
  - x: 3
    y: 3
---
...
●─○
...`
	createTempTileFile(t, dir, "valid.md", content)

	tiles, err := loadAllTiles(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(tiles) != 1 {
		t.Errorf("expected 1 tile, got %d", len(tiles))
	}

	if _, ok := tiles["valid.md"]; !ok {
		t.Error("expected tile 'valid.md' to be loaded")
	}
}

func TestLoadAllTiles_SkipsNonMdFiles(t *testing.T) {
	dir := t.TempDir()

	// Create a non-.md file
	createTempTileFile(t, dir, "readme.txt", "not a tile")

	tiles, err := loadAllTiles(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(tiles) != 0 {
		t.Errorf("expected 0 tiles, got %d", len(tiles))
	}
}

func TestLoadAllTiles_ReportsErrors(t *testing.T) {
	dir := t.TempDir()

	// Create invalid tile (missing ENTRY)
	content := `---
title: invalid
path:
  - x: 2
    y: 1
    type: EXIT
size:
  - x: 3
    y: 3
---
...`
	createTempTileFile(t, dir, "invalid.md", content)

	tiles, err := loadAllTiles(dir)
	if err == nil {
		t.Fatal("expected error for invalid tile")
	}

	// Should still return empty map
	if tiles == nil {
		t.Error("expected non-nil tiles map even with errors")
	}
}

func TestLoadAllTiles_NonexistentDirectory(t *testing.T) {
	_, err := loadAllTiles("/nonexistent/directory")
	if err == nil {
		t.Fatal("expected error for nonexistent directory")
	}
}

// =============================================================================
// Tests for createGrid
// =============================================================================

func TestCreateGrid_Basic(t *testing.T) {
	grid := createGrid(5, 3, '.')

	if len(grid) != 3 {
		t.Errorf("expected 3 rows, got %d", len(grid))
	}

	for i, row := range grid {
		if len(row) != 5 {
			t.Errorf("row %d: expected 5 columns, got %d", i, len(row))
		}
		for j, char := range row {
			if char != '.' {
				t.Errorf("grid[%d][%d]: expected '.', got '%c'", i, j, char)
			}
		}
	}
}

func TestCreateGrid_DifferentFillChar(t *testing.T) {
	grid := createGrid(2, 2, '#')

	for i, row := range grid {
		for j, char := range row {
			if char != '#' {
				t.Errorf("grid[%d][%d]: expected '#', got '%c'", i, j, char)
			}
		}
	}
}

func TestCreateGrid_SingleCell(t *testing.T) {
	grid := createGrid(1, 1, 'X')

	if len(grid) != 1 || len(grid[0]) != 1 {
		t.Error("expected 1x1 grid")
	}
	if grid[0][0] != 'X' {
		t.Errorf("expected 'X', got '%c'", grid[0][0])
	}
}

// =============================================================================
// Tests for snapshotGridRegion and restoreGridRegion
// =============================================================================

func TestSnapshotGridRegion_Basic(t *testing.T) {
	grid := [][]rune{
		{'A', 'B', 'C', 'D'},
		{'E', 'F', 'G', 'H'},
		{'I', 'J', 'K', 'L'},
	}

	tile := &TileInfo{Width: 2, Height: 2}
	snapshot := snapshotGridRegion(grid, tile, 1, 1)

	expected := [][]rune{
		{'F', 'G'},
		{'J', 'K'},
	}

	if !gridsEqual(snapshot, expected) {
		t.Errorf("snapshot mismatch: got %v, expected %v", snapshot, expected)
	}
}

func TestSnapshotGridRegion_AtEdge(t *testing.T) {
	grid := [][]rune{
		{'A', 'B'},
		{'C', 'D'},
	}

	tile := &TileInfo{Width: 2, Height: 2}
	snapshot := snapshotGridRegion(grid, tile, 0, 0)

	if !gridsEqual(snapshot, grid) {
		t.Errorf("snapshot should equal grid at (0,0)")
	}
}

func TestSnapshotGridRegion_PartiallyOutOfBounds(t *testing.T) {
	grid := [][]rune{
		{'A', 'B'},
		{'C', 'D'},
	}

	tile := &TileInfo{Width: 3, Height: 3}
	snapshot := snapshotGridRegion(grid, tile, 0, 0)

	// Should fill out-of-bounds areas with '.'
	if len(snapshot) != 3 || len(snapshot[0]) != 3 {
		t.Error("expected 3x3 snapshot")
	}

	if snapshot[0][2] != '.' || snapshot[2][0] != '.' {
		t.Error("out-of-bounds cells should be '.'")
	}
}

func TestRestoreGridRegion_Basic(t *testing.T) {
	grid := [][]rune{
		{'X', 'X', 'X'},
		{'X', 'X', 'X'},
		{'X', 'X', 'X'},
	}

	snapshot := [][]rune{
		{'A', 'B'},
		{'C', 'D'},
	}

	restoreGridRegion(grid, snapshot, 1, 1)

	expected := [][]rune{
		{'X', 'X', 'X'},
		{'X', 'A', 'B'},
		{'X', 'C', 'D'},
	}

	if !gridsEqual(grid, expected) {
		t.Errorf("restore mismatch: got %v, expected %v", grid, expected)
	}
}

func TestSnapshotAndRestore_RoundTrip(t *testing.T) {
	original := [][]rune{
		{'A', 'B', 'C'},
		{'D', 'E', 'F'},
		{'G', 'H', 'I'},
	}

	// Make a copy to modify
	grid := make([][]rune, len(original))
	for i := range original {
		grid[i] = make([]rune, len(original[i]))
		copy(grid[i], original[i])
	}

	tile := &TileInfo{Width: 2, Height: 2}

	// Snapshot a region
	snapshot := snapshotGridRegion(grid, tile, 1, 1)

	// Modify the grid
	grid[1][1] = 'X'
	grid[1][2] = 'X'
	grid[2][1] = 'X'
	grid[2][2] = 'X'

	// Restore
	restoreGridRegion(grid, snapshot, 1, 1)

	// Should be back to original
	if !gridsEqual(grid, original) {
		t.Errorf("round trip failed: got %v, expected %v", grid, original)
	}
}

// =============================================================================
// Tests for translateTilePath
// =============================================================================

func TestTranslateTilePath_Basic(t *testing.T) {
	tile := &TileInfo{
		Name: "test.md",
		Path: []PathPoint{
			{X: 0, Y: 1, Type: "ENTRY"},
			{X: 1, Y: 1, Type: "STRAIGHT_H"},
			{X: 2, Y: 1, Type: "EXIT"},
		},
	}

	segments := translateTilePath(tile, 5, 3)

	if len(segments) != 3 {
		t.Fatalf("expected 3 segments, got %d", len(segments))
	}

	// Check first segment (ENTRY at offset 5,3)
	if segments[0].GridX != 5 || segments[0].GridY != 4 {
		t.Errorf("expected ENTRY at (5,4), got (%d,%d)", segments[0].GridX, segments[0].GridY)
	}
	if segments[0].Type != "ENTRY" {
		t.Errorf("expected type ENTRY, got %s", segments[0].Type)
	}
	if segments[0].TileName != "test.md" {
		t.Errorf("expected tile name 'test.md', got '%s'", segments[0].TileName)
	}

	// Check last segment (EXIT)
	if segments[2].GridX != 7 || segments[2].GridY != 4 {
		t.Errorf("expected EXIT at (7,4), got (%d,%d)", segments[2].GridX, segments[2].GridY)
	}
}

func TestTranslateTilePath_ZeroOffset(t *testing.T) {
	tile := &TileInfo{
		Name: "test.md",
		Path: []PathPoint{
			{X: 0, Y: 0, Type: "ENTRY"},
			{X: 2, Y: 2, Type: "EXIT"},
		},
	}

	segments := translateTilePath(tile, 0, 0)

	if segments[0].GridX != 0 || segments[0].GridY != 0 {
		t.Errorf("expected (0,0), got (%d,%d)", segments[0].GridX, segments[0].GridY)
	}
	if segments[1].GridX != 2 || segments[1].GridY != 2 {
		t.Errorf("expected (2,2), got (%d,%d)", segments[1].GridX, segments[1].GridY)
	}
}

func TestTranslateTilePath_EmptyPath(t *testing.T) {
	tile := &TileInfo{
		Name: "test.md",
		Path: []PathPoint{},
	}

	segments := translateTilePath(tile, 5, 5)

	if len(segments) != 0 {
		t.Errorf("expected empty segments, got %d", len(segments))
	}
}

// =============================================================================
// Tests for rebuildWaypoints
// =============================================================================

func TestRebuildWaypoints_SingleTile(t *testing.T) {
	tile := &TileInfo{
		Name: "tile1.md",
		Path: []PathPoint{
			{X: 0, Y: 1, Type: "ENTRY"},
			{X: 1, Y: 1, Type: "STRAIGHT_H"},
			{X: 2, Y: 1, Type: "EXIT"},
		},
	}

	stack := []StackEntry{
		{Tile: tile, OffsetX: 0, OffsetY: 0},
	}

	waypoints := rebuildWaypoints(stack)

	if len(waypoints) != 3 {
		t.Fatalf("expected 3 waypoints, got %d", len(waypoints))
	}

	if waypoints[0].Type != "ENTRY" || waypoints[2].Type != "EXIT" {
		t.Error("waypoint types not correct")
	}
}

func TestRebuildWaypoints_MultipleTiles(t *testing.T) {
	tile1 := &TileInfo{
		Name: "tile1.md",
		Path: []PathPoint{
			{X: 0, Y: 0, Type: "ENTRY"},
			{X: 2, Y: 0, Type: "EXIT"},
		},
	}

	tile2 := &TileInfo{
		Name: "tile2.md",
		Path: []PathPoint{
			{X: 0, Y: 0, Type: "ENTRY"},
			{X: 1, Y: 0, Type: "CORNER_NW"},
			{X: 2, Y: 0, Type: "EXIT"},
		},
	}

	stack := []StackEntry{
		{Tile: tile1, OffsetX: 0, OffsetY: 5},
		{Tile: tile2, OffsetX: 2, OffsetY: 5},
	}

	waypoints := rebuildWaypoints(stack)

	if len(waypoints) != 5 {
		t.Fatalf("expected 5 waypoints (2+3), got %d", len(waypoints))
	}

	// First tile's waypoints
	if waypoints[0].TileName != "tile1.md" {
		t.Errorf("expected tile1.md, got %s", waypoints[0].TileName)
	}
	if waypoints[0].GridX != 0 || waypoints[0].GridY != 5 {
		t.Errorf("expected (0,5), got (%d,%d)", waypoints[0].GridX, waypoints[0].GridY)
	}

	// Second tile's waypoints
	if waypoints[2].TileName != "tile2.md" {
		t.Errorf("expected tile2.md, got %s", waypoints[2].TileName)
	}
	if waypoints[3].Type != "CORNER_NW" {
		t.Errorf("expected CORNER_NW, got %s", waypoints[3].Type)
	}
}

func TestRebuildWaypoints_EmptyStack(t *testing.T) {
	stack := []StackEntry{}
	waypoints := rebuildWaypoints(stack)

	if len(waypoints) != 0 {
		t.Errorf("expected empty waypoints, got %d", len(waypoints))
	}
}

// =============================================================================
// Tests for placeTileOnGrid
// =============================================================================

func TestPlaceTileOnGrid_Basic(t *testing.T) {
	grid := createGrid(5, 3, '.')

	tile := &TileInfo{
		Width:  3,
		Height: 1,
		Grid: [][]rune{
			{'●', '─', '○'},
		},
	}

	placeTileOnGrid(grid, tile, 1, 1)

	if grid[1][1] != '●' || grid[1][2] != '─' || grid[1][3] != '○' {
		t.Errorf("tile not placed correctly: row 1 = %v", string(grid[1]))
	}

	// Other cells should remain '.'
	if grid[0][0] != '.' || grid[2][4] != '.' {
		t.Error("non-tile cells should remain '.'")
	}
}

func TestPlaceTileOnGrid_DoesNotOverwriteWithDots(t *testing.T) {
	grid := [][]rune{
		{'A', 'B', 'C'},
		{'D', 'E', 'F'},
	}

	tile := &TileInfo{
		Width:  3,
		Height: 1,
		Grid: [][]rune{
			{'.', 'X', '.'},
		},
	}

	placeTileOnGrid(grid, tile, 0, 0)

	// Only 'X' should be placed, dots should not overwrite
	expected := [][]rune{
		{'A', 'X', 'C'},
		{'D', 'E', 'F'},
	}

	if !gridsEqual(grid, expected) {
		t.Errorf("got %v, expected %v", grid, expected)
	}
}

func TestPlaceTileOnGrid_ClipsAtBoundary(t *testing.T) {
	grid := createGrid(3, 3, '.')

	tile := &TileInfo{
		Width:  3,
		Height: 3,
		Grid: [][]rune{
			{'A', 'B', 'C'},
			{'D', 'E', 'F'},
			{'G', 'H', 'I'},
		},
	}

	// Place at offset that goes partially out of bounds
	placeTileOnGrid(grid, tile, 2, 2)

	// Only 'A' should be placed (at grid[2][2])
	if grid[2][2] != 'A' {
		t.Errorf("expected 'A' at [2][2], got '%c'", grid[2][2])
	}

	// Other positions should still be '.'
	if grid[0][0] != '.' {
		t.Error("cells outside tile should be unchanged")
	}
}

// =============================================================================
// Tests for buildSolution
// =============================================================================

func TestBuildSolution_InvalidWidth(t *testing.T) {
	tiles := map[string]*TileInfo{"test": {}}

	_, err := buildSolution(tiles, 0, 10, 5, LeftToRight)
	if err == nil {
		t.Fatal("expected error for width=0")
	}

	_, err = buildSolution(tiles, -1, 10, 5, LeftToRight)
	if err == nil {
		t.Fatal("expected error for negative width")
	}
}

func TestBuildSolution_InvalidHeight(t *testing.T) {
	tiles := map[string]*TileInfo{"test": {}}

	_, err := buildSolution(tiles, 10, 0, 5, LeftToRight)
	if err == nil {
		t.Fatal("expected error for height=0")
	}

	_, err = buildSolution(tiles, 10, -1, 5, LeftToRight)
	if err == nil {
		t.Fatal("expected error for negative height")
	}
}

func TestBuildSolution_InvalidStartY(t *testing.T) {
	tiles := map[string]*TileInfo{"test": {}}

	_, err := buildSolution(tiles, 10, 10, -1, LeftToRight)
	if err == nil {
		t.Fatal("expected error for negative startY")
	}

	_, err = buildSolution(tiles, 10, 10, 10, LeftToRight)
	if err == nil {
		t.Fatal("expected error for startY >= height")
	}
}

func TestBuildSolution_NoTiles(t *testing.T) {
	tiles := map[string]*TileInfo{}

	_, err := buildSolution(tiles, 10, 10, 5, LeftToRight)
	if err == nil {
		t.Fatal("expected error for empty tiles")
	}
}

func TestBuildSolution_SimpleSolution(t *testing.T) {
	// Create a simple tile that overhangs to complete the path
	// Tile width=5, exit at X=4, placed at offset 0 means exitX=4
	// For exitX to equal grid width, grid width must be 4
	// So tile overhangs by 1 column, which is allowed when exitX==width
	tile := &TileInfo{
		Name:   "simple",
		Entry:  Point{X: 0, Y: 1},
		Exit:   Point{X: 4, Y: 1},
		Width:  5,
		Height: 3,
		Path: []PathPoint{
			{X: 0, Y: 1, Type: "ENTRY"},
			{X: 1, Y: 1, Type: "STRAIGHT_H"},
			{X: 2, Y: 1, Type: "STRAIGHT_H"},
			{X: 3, Y: 1, Type: "STRAIGHT_H"},
			{X: 4, Y: 1, Type: "EXIT"},
		},
		Grid: [][]rune{
			{'.', '.', '.', '.', '.'},
			{'●', '─', '─', '─', '○'},
			{'.', '.', '.', '.', '.'},
		},
	}

	tiles := map[string]*TileInfo{"simple": tile}

	// Grid width=4, so exitX (4) == width (4) triggers success
	solution, err := buildSolution(tiles, 4, 5, 2, LeftToRight)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if solution == nil {
		t.Fatal("expected solution, got nil")
	}

	if len(solution.Path) != 1 {
		t.Errorf("expected 1 tile in path, got %d", len(solution.Path))
	}

	if solution.Path[0].Tile.Name != "simple" {
		t.Errorf("expected tile 'simple', got '%s'", solution.Path[0].Tile.Name)
	}

	// Verify waypoints are populated
	if len(solution.Waypoints) != 5 {
		t.Errorf("expected 5 waypoints, got %d", len(solution.Waypoints))
	}

	// Check first and last waypoint
	if solution.Waypoints[0].Type != "ENTRY" {
		t.Errorf("expected first waypoint to be ENTRY, got %s", solution.Waypoints[0].Type)
	}
	if solution.Waypoints[4].Type != "EXIT" {
		t.Errorf("expected last waypoint to be EXIT, got %s", solution.Waypoints[4].Type)
	}
}

func TestBuildSolution_MultipleTiles(t *testing.T) {
	// Create tiles that need to be chained
	tile1 := &TileInfo{
		Name:   "left",
		Entry:  Point{X: 0, Y: 0},
		Exit:   Point{X: 2, Y: 0},
		Width:  3,
		Height: 1,
		Path: []PathPoint{
			{X: 0, Y: 0, Type: "ENTRY"},
			{X: 1, Y: 0, Type: "STRAIGHT_H"},
			{X: 2, Y: 0, Type: "EXIT"},
		},
		Grid: [][]rune{{'●', '─', '○'}},
	}

	tile2 := &TileInfo{
		Name:   "right",
		Entry:  Point{X: 0, Y: 0},
		Exit:   Point{X: 2, Y: 0},
		Width:  3,
		Height: 1,
		Path: []PathPoint{
			{X: 0, Y: 0, Type: "ENTRY"},
			{X: 1, Y: 0, Type: "STRAIGHT_H"},
			{X: 2, Y: 0, Type: "EXIT"},
		},
		Grid: [][]rune{{'●', '─', '○'}},
	}

	tiles := map[string]*TileInfo{
		"left":  tile1,
		"right": tile2,
	}

	// Grid width 6, so needs 2 tiles of width 3 (each advances by exit.X = 2)
	// Actually: first tile at offset 0, exit at 2
	// Second tile entry at 2, so offset = 2-0 = 2, exit at 2+2=4
	// Third tile entry at 4, offset = 4-0 = 4, exit at 4+2=6 = width. Success!
	// So we need width = 6 for this to work with 3 tiles
	solution, err := buildSolution(tiles, 6, 3, 1, LeftToRight)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if solution == nil {
		t.Fatal("expected solution")
	}

	// Should need 3 tiles to span width 6
	if len(solution.Path) != 3 {
		t.Errorf("expected 3 tiles in path, got %d", len(solution.Path))
	}

	// Each tile has 3 waypoints, so 3 tiles = 9 waypoints
	if len(solution.Waypoints) != 9 {
		t.Errorf("expected 9 waypoints, got %d", len(solution.Waypoints))
	}
}

func TestBuildSolution_NoSolutionPossible(t *testing.T) {
	// Create a tile that's too tall for the grid when placed at startY
	tile := &TileInfo{
		Name:   "tall",
		Entry:  Point{X: 0, Y: 5}, // Entry at Y=5 in tile
		Exit:   Point{X: 2, Y: 5},
		Width:  3,
		Height: 10, // Very tall
		Grid:   createGrid(3, 10, '.'),
	}

	tiles := map[string]*TileInfo{"tall": tile}

	// Grid height 5, startY=2, tile needs Entry at Y=5 relative
	// So offsetY = 2 - 5 = -3, which is invalid
	_, err := buildSolution(tiles, 10, 5, 2, LeftToRight)
	if err == nil {
		t.Fatal("expected error for impossible solution")
	}
}

func TestBuildSolution_BacktrackingRequired(t *testing.T) {
	// Create tiles where first choice might not work
	// A tile that goes up
	tileUp := &TileInfo{
		Name:   "up",
		Entry:  Point{X: 0, Y: 2},
		Exit:   Point{X: 2, Y: 0},
		Width:  3,
		Height: 3,
		Grid: [][]rune{
			{'.', '.', '○'},
			{'.', '┌', '┘'},
			{'●', '┘', '.'},
		},
	}

	// A straight tile
	tileStraight := &TileInfo{
		Name:   "straight",
		Entry:  Point{X: 0, Y: 1},
		Exit:   Point{X: 2, Y: 1},
		Width:  3,
		Height: 3,
		Grid: [][]rune{
			{'.', '.', '.'},
			{'●', '─', '○'},
			{'.', '.', '.'},
		},
	}

	tiles := map[string]*TileInfo{
		"up":       tileUp,
		"straight": tileStraight,
	}

	// With startY at middle, both tiles should work for different scenarios
	solution, err := buildSolution(tiles, 6, 5, 2, LeftToRight)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if solution == nil {
		t.Fatal("expected solution")
	}

	// Verify the path connects from start to end
	if len(solution.Path) < 1 {
		t.Error("expected at least one tile in path")
	}
}

// =============================================================================
// Tests for Solution struct
// =============================================================================

func TestSolution_ContainsValidGrid(t *testing.T) {
	tile := &TileInfo{
		Name:   "test",
		Entry:  Point{X: 0, Y: 1},
		Exit:   Point{X: 4, Y: 1},
		Width:  5,
		Height: 3,
		Grid: [][]rune{
			{'.', '.', '.', '.', '.'},
			{'●', '─', '─', '─', '○'},
			{'.', '.', '.', '.', '.'},
		},
	}

	tiles := map[string]*TileInfo{"test": tile}

	// Grid width=4 so exitX (4) == width (4) triggers success
	solution, err := buildSolution(tiles, 4, 5, 2, LeftToRight)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check grid dimensions
	if len(solution.Grid) != 5 {
		t.Errorf("expected grid height 5, got %d", len(solution.Grid))
	}

	for i, row := range solution.Grid {
		if len(row) != 4 {
			t.Errorf("row %d: expected width 4, got %d", i, len(row))
		}
	}

	// Check that tile was placed (only first 4 columns fit in grid)
	if solution.Grid[2][0] != '●' {
		t.Errorf("expected '●' at start position, got '%c'", solution.Grid[2][0])
	}
}

// =============================================================================
// Tests for RightToLeft direction
// =============================================================================

func TestBuildSolution_RightToLeft_Simple(t *testing.T) {
	// Create a simple tile
	// For RTL: we align EXIT with current position and move toward ENTRY
	tile := &TileInfo{
		Name:   "simple",
		Entry:  Point{X: 0, Y: 1},
		Exit:   Point{X: 4, Y: 1},
		Width:  5,
		Height: 3,
		Path: []PathPoint{
			{X: 0, Y: 1, Type: "ENTRY"},
			{X: 1, Y: 1, Type: "STRAIGHT_H"},
			{X: 2, Y: 1, Type: "STRAIGHT_H"},
			{X: 3, Y: 1, Type: "STRAIGHT_H"},
			{X: 4, Y: 1, Type: "EXIT"},
		},
		Grid: [][]rune{
			{'.', '.', '.', '.', '.'},
			{'●', '─', '─', '─', '○'},
			{'.', '.', '.', '.', '.'},
		},
	}

	tiles := map[string]*TileInfo{"simple": tile}

	// Grid width=4, start at right edge (x=4)
	// Tile EXIT is at x=4, so offsetX = 4 - 4 = 0
	// Tile ENTRY is at x=0, so entryX = 0 + 0 = 0 = success!
	solution, err := buildSolution(tiles, 4, 5, 2, RightToLeft)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if solution == nil {
		t.Fatal("expected solution, got nil")
	}

	if len(solution.Path) != 1 {
		t.Errorf("expected 1 tile in path, got %d", len(solution.Path))
	}

	// Verify waypoints
	if len(solution.Waypoints) != 5 {
		t.Errorf("expected 5 waypoints, got %d", len(solution.Waypoints))
	}
}

func TestBuildSolution_RightToLeft_MultipleTiles(t *testing.T) {
	tile := &TileInfo{
		Name:   "segment",
		Entry:  Point{X: 0, Y: 0},
		Exit:   Point{X: 2, Y: 0},
		Width:  3,
		Height: 1,
		Path: []PathPoint{
			{X: 0, Y: 0, Type: "ENTRY"},
			{X: 1, Y: 0, Type: "STRAIGHT_H"},
			{X: 2, Y: 0, Type: "EXIT"},
		},
		Grid: [][]rune{{'●', '─', '○'}},
	}

	tiles := map[string]*TileInfo{"segment": tile}

	// Grid width 6, start at right edge (x=6)
	// First tile: EXIT at 2, so offsetX = 6 - 2 = 4, ENTRY at 4 + 0 = 4
	// Second tile: EXIT at 2, so offsetX = 4 - 2 = 2, ENTRY at 2 + 0 = 2
	// Third tile: EXIT at 2, so offsetX = 2 - 2 = 0, ENTRY at 0 + 0 = 0 = success!
	solution, err := buildSolution(tiles, 6, 3, 1, RightToLeft)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if solution == nil {
		t.Fatal("expected solution")
	}

	// Should need 3 tiles to span width 6
	if len(solution.Path) != 3 {
		t.Errorf("expected 3 tiles in path, got %d", len(solution.Path))
	}

	// Each tile has 3 waypoints, so 3 tiles = 9 waypoints
	if len(solution.Waypoints) != 9 {
		t.Errorf("expected 9 waypoints, got %d", len(solution.Waypoints))
	}
}

func TestBuildSolution_RightToLeft_Integration(t *testing.T) {
	// Skip if tiles directory doesn't exist
	if _, err := os.Stat("./tiles"); os.IsNotExist(err) {
		t.Skip("tiles directory not found, skipping integration test")
	}

	tiles, err := loadAllTiles("./tiles")
	if err != nil {
		t.Logf("Warning loading tiles: %v", err)
	}

	if len(tiles) == 0 {
		t.Fatal("no tiles loaded from ./tiles directory")
	}

	// Try to build a right-to-left solution
	solution, err := buildSolution(tiles, 20, 10, 5, RightToLeft)
	if err != nil {
		t.Fatalf("failed to build RTL solution: %v", err)
	}

	if solution == nil {
		t.Fatal("expected solution")
	}

	t.Logf("RTL Solution found with %d tiles", len(solution.Path))
}

// =============================================================================
// Integration test with real tiles directory
// =============================================================================

func TestIntegration_LoadAndBuildWithRealTiles(t *testing.T) {
	// Skip if tiles directory doesn't exist
	if _, err := os.Stat("./tiles"); os.IsNotExist(err) {
		t.Skip("tiles directory not found, skipping integration test")
	}

	tiles, err := loadAllTiles("./tiles")
	if err != nil {
		// Log warning but don't fail - some tiles might have issues
		t.Logf("Warning loading tiles: %v", err)
	}

	if len(tiles) == 0 {
		t.Fatal("no tiles loaded from ./tiles directory")
	}

	t.Logf("Loaded %d tiles", len(tiles))

	// Try to build a solution
	solution, err := buildSolution(tiles, 20, 10, 5, LeftToRight)
	if err != nil {
		t.Fatalf("failed to build solution: %v", err)
	}

	if solution == nil {
		t.Fatal("expected solution")
	}

	t.Logf("Solution found with %d tiles", len(solution.Path))

	// Verify solution dimensions
	if solution.Width != 20 || solution.Height != 10 {
		t.Errorf("expected solution dimensions 20x10, got %dx%d", solution.Width, solution.Height)
	}
}

// =============================================================================
// Benchmarks
// =============================================================================

func BenchmarkCreateGrid(b *testing.B) {
	for i := 0; i < b.N; i++ {
		createGrid(100, 100, '.')
	}
}

func BenchmarkPlaceTileOnGrid(b *testing.B) {
	grid := createGrid(100, 100, '.')
	tile := &TileInfo{
		Width:  10,
		Height: 10,
		Grid:   createGrid(10, 10, 'X'),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		placeTileOnGrid(grid, tile, 45, 45)
	}
}

func BenchmarkSnapshotGridRegion(b *testing.B) {
	grid := createGrid(100, 100, '.')
	tile := &TileInfo{Width: 10, Height: 10}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		snapshotGridRegion(grid, tile, 45, 45)
	}
}

func BenchmarkBuildSolution(b *testing.B) {
	tile := &TileInfo{
		Name:   "bench",
		Entry:  Point{X: 0, Y: 1},
		Exit:   Point{X: 4, Y: 1},
		Width:  5,
		Height: 3,
		Grid: [][]rune{
			{'.', '.', '.', '.', '.'},
			{'●', '─', '─', '─', '○'},
			{'.', '.', '.', '.', '.'},
		},
	}
	tiles := map[string]*TileInfo{"bench": tile}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = buildSolution(tiles, 20, 10, 5, LeftToRight)
	}
}
