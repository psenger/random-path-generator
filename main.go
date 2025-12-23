package main

import (
	"errors"
	"flag"
	"fmt"
	"maps"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// PathPoint represents a single point in the tile's path with its type.
type PathPoint struct {
	X    int    `yaml:"x"`
	Y    int    `yaml:"y"`
	Type string `yaml:"type"`
}

// Size represents the dimensions of a tile.
type Size struct {
	X int `yaml:"x"`
	Y int `yaml:"y"`
}

// TileMeta holds the parsed YAML frontmatter for a tile.
type TileMeta struct {
	Title string      `yaml:"title"`
	Path  []PathPoint `yaml:"path"`
	Size  []Size      `yaml:"size"`
}

// Point represents an x,y coordinate.
type Point struct {
	X int
	Y int
}

// TileInfo holds extracted tile metadata for easier access.
type TileInfo struct {
	Name   string
	Entry  Point
	Exit   Point
	Width  int
	Height int
	Grid   [][]rune
	Path   []PathPoint // Full path with all waypoints
}

// PathSegment represents a path waypoint translated to grid coordinates.
type PathSegment struct {
	GridX    int    // X position on the solution grid
	GridY    int    // Y position on the solution grid
	Type     string // Path type (ENTRY, EXIT, STRAIGHT_H, CORNER_NW, etc.)
	TileName string // Which tile this segment came from
}

// StackEntry represents a placed tile in the solution stack.
type StackEntry struct {
	Tile           *TileInfo
	OffsetX        int
	OffsetY        int
	GridSnapshot   [][]rune        // snapshot of grid cells before this tile was placed
	RejectedBefore map[string]bool // tiles rejected before this one was chosen
}

// Solution represents a successful path solution.
type Solution struct {
	Grid      [][]rune
	Path      []StackEntry
	Waypoints []PathSegment // All path waypoints in grid coordinates
	Width     int
	Height    int
}

// Direction represents the path generation direction.
type Direction int

const (
	LeftToRight Direction = iota // Start at left edge, end at right edge
	RightToLeft                  // Start at right edge, end at left edge
)

// loadMapFile parses a single .md file: frontmatter and ASCII map.
func loadMapFile(filePath string) (*TileMeta, [][]rune, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read file %s: %w", filePath, err)
	}

	lines := strings.Split(string(content), "\n")

	// Find frontmatter delimiters (--- ... ---)
	var yamlLines []string
	inYAML := false
	contentStart := 0
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "---" {
			if !inYAML {
				inYAML = true
				continue
			} else {
				inYAML = false
				contentStart = i + 1
				break
			}
		}
		if inYAML {
			yamlLines = append(yamlLines, line)
		}
	}

	if contentStart == 0 {
		return nil, nil, fmt.Errorf("no valid frontmatter found in %s", filePath)
	}

	// Unmarshal YAML into typed struct
	var meta TileMeta
	yamlContent := strings.Join(yamlLines, "\n")
	if err := yaml.Unmarshal([]byte(yamlContent), &meta); err != nil {
		return nil, nil, fmt.Errorf("failed to unmarshal YAML in %s: %w", filePath, err)
	}

	// Build the 2D grid from remaining lines
	var grid [][]rune
	maxWidth := 0
	for _, line := range lines[contentStart:] {
		if strings.TrimSpace(line) == "" {
			continue
		}
		row := []rune(line)
		if len(row) > maxWidth {
			maxWidth = len(row)
		}
		grid = append(grid, row)
	}

	// Normalize all rows to the same width
	for i := range grid {
		if len(grid[i]) < maxWidth {
			padding := make([]rune, maxWidth-len(grid[i]))
			for j := range padding {
				padding[j] = '.'
			}
			grid[i] = append(grid[i], padding...)
		}
	}

	return &meta, grid, nil
}

// extractTileInfo converts TileMeta and grid into TileInfo with validation.
func extractTileInfo(name string, meta *TileMeta, grid [][]rune) (*TileInfo, error) {
	// Validate size
	if len(meta.Size) == 0 {
		return nil, fmt.Errorf("tile %s: missing size in metadata", name)
	}
	size := meta.Size[0]
	if size.X <= 0 || size.Y <= 0 {
		return nil, fmt.Errorf("tile %s: invalid size (%d, %d)", name, size.X, size.Y)
	}

	// Validate path exists
	if len(meta.Path) == 0 {
		return nil, fmt.Errorf("tile %s: missing path in metadata", name)
	}

	// Find ENTRY and EXIT
	var entry, exit *Point
	var foundEntry, foundExit bool

	for _, p := range meta.Path {
		switch p.Type {
		case "ENTRY":
			if foundEntry {
				return nil, fmt.Errorf("tile %s: multiple ENTRY points found", name)
			}
			entry = &Point{X: p.X, Y: p.Y}
			foundEntry = true
		case "EXIT":
			if foundExit {
				return nil, fmt.Errorf("tile %s: multiple EXIT points found", name)
			}
			exit = &Point{X: p.X, Y: p.Y}
			foundExit = true
		}
	}

	if !foundEntry {
		return nil, fmt.Errorf("tile %s: no ENTRY point found in path", name)
	}
	if !foundExit {
		return nil, fmt.Errorf("tile %s: no EXIT point found in path", name)
	}

	// Validate ENTRY is on left edge
	if entry.X != 0 {
		return nil, fmt.Errorf("tile %s: ENTRY must be on left edge (x=0), got x=%d", name, entry.X)
	}

	// Validate EXIT is on right edge
	if exit.X != size.X-1 {
		return nil, fmt.Errorf("tile %s: EXIT must be on right edge (x=%d), got x=%d", name, size.X-1, exit.X)
	}

	return &TileInfo{
		Name:   name,
		Entry:  *entry,
		Exit:   *exit,
		Width:  size.X,
		Height: size.Y,
		Grid:   grid,
		Path:   meta.Path, // Preserve full path with all waypoints and types
	}, nil
}

// loadAllTiles loads all .md files in the directory and returns validated TileInfo.
func loadAllTiles(dirPath string) (map[string]*TileInfo, error) {
	files, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory %s: %w", dirPath, err)
	}

	tiles := make(map[string]*TileInfo)
	var loadErrors []string

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".md") {
			continue
		}
		filePath := filepath.Join(dirPath, file.Name())
		meta, grid, err := loadMapFile(filePath)
		if err != nil {
			loadErrors = append(loadErrors, fmt.Sprintf("%s: %v", file.Name(), err))
			continue
		}

		info, err := extractTileInfo(file.Name(), meta, grid)
		if err != nil {
			loadErrors = append(loadErrors, err.Error())
			continue
		}

		tiles[file.Name()] = info
	}

	if len(loadErrors) > 0 {
		return tiles, fmt.Errorf("tile loading errors:\n  %s", strings.Join(loadErrors, "\n  "))
	}

	return tiles, nil
}

// createGrid creates a new grid filled with the specified character.
func createGrid(width, height int, fill rune) [][]rune {
	grid := make([][]rune, height)
	for i := range grid {
		grid[i] = make([]rune, width)
		for j := range grid[i] {
			grid[i][j] = fill
		}
	}
	return grid
}

// snapshotGridRegion captures the current state of grid cells that will be affected by a tile.
func snapshotGridRegion(grid [][]rune, tile *TileInfo, offsetX, offsetY int) [][]rune {
	snapshot := make([][]rune, tile.Height)
	for y := 0; y < tile.Height; y++ {
		snapshot[y] = make([]rune, tile.Width)
		for x := 0; x < tile.Width; x++ {
			gridY := offsetY + y
			gridX := offsetX + x
			if gridY >= 0 && gridY < len(grid) && gridX >= 0 && gridX < len(grid[0]) {
				snapshot[y][x] = grid[gridY][gridX]
			} else {
				snapshot[y][x] = '.'
			}
		}
	}
	return snapshot
}

// restoreGridRegion restores grid cells from a snapshot.
func restoreGridRegion(grid [][]rune, snapshot [][]rune, offsetX, offsetY int) {
	for y, row := range snapshot {
		for x, char := range row {
			gridY := offsetY + y
			gridX := offsetX + x
			if gridY >= 0 && gridY < len(grid) && gridX >= 0 && gridX < len(grid[0]) {
				grid[gridY][gridX] = char
			}
		}
	}
}

// translateTilePath converts a tile's path points to grid coordinates.
func translateTilePath(tile *TileInfo, offsetX, offsetY int) []PathSegment {
	segments := make([]PathSegment, len(tile.Path))
	for i, p := range tile.Path {
		segments[i] = PathSegment{
			GridX:    offsetX + p.X,
			GridY:    offsetY + p.Y,
			Type:     p.Type,
			TileName: tile.Name,
		}
	}
	return segments
}

// rebuildWaypoints reconstructs the full waypoint list from the stack.
func rebuildWaypoints(stack []StackEntry) []PathSegment {
	var waypoints []PathSegment
	for _, entry := range stack {
		segments := translateTilePath(entry.Tile, entry.OffsetX, entry.OffsetY)
		waypoints = append(waypoints, segments...)
	}
	return waypoints
}

// placeTileOnGrid renders a tile onto the grid at the given offset.
func placeTileOnGrid(grid [][]rune, tile *TileInfo, offsetX, offsetY int) {
	for y, row := range tile.Grid {
		for x, char := range row {
			gridY := offsetY + y
			gridX := offsetX + x
			if gridY >= 0 && gridY < len(grid) && gridX >= 0 && gridX < len(grid[0]) {
				if char != '.' {
					grid[gridY][gridX] = char
				}
			}
		}
	}
}

// buildSolution attempts to build a path across the grid using tiles.
// Direction controls whether the path goes left-to-right or right-to-left.
// Returns the solution if found, or an error if no solution exists.
func buildSolution(tiles map[string]*TileInfo, width, height, startY int, direction Direction) (*Solution, error) {
	// Input validation
	if width <= 0 {
		return nil, fmt.Errorf("width must be positive, got %d", width)
	}
	if height <= 0 {
		return nil, fmt.Errorf("height must be positive, got %d", height)
	}
	if startY < 0 || startY >= height {
		return nil, fmt.Errorf("startY must be in range [0, %d), got %d", height, startY)
	}
	if len(tiles) == 0 {
		return nil, errors.New("no tiles provided")
	}

	// Get sorted tile names for deterministic behavior when debugging
	var tileNames []string
	for name := range tiles {
		tileNames = append(tileNames, name)
	}
	sort.Strings(tileNames)

	// Shuffle for randomness
	rand.Shuffle(len(tileNames), func(i, j int) {
		tileNames[i], tileNames[j] = tileNames[j], tileNames[i]
	})

	// Create the grid
	grid := createGrid(width, height, '.')

	// Current position depends on direction
	var currentX, currentY int
	if direction == LeftToRight {
		currentX = 0 // Start at left edge
	} else {
		currentX = width // Start at right edge
	}
	currentY = startY

	// Stack for backtracking
	var stack []StackEntry

	// Rejection set for current position
	rejected := make(map[string]bool)

	for {
		// Get available tiles (not rejected)
		var available []string
		for _, name := range tileNames {
			if !rejected[name] {
				available = append(available, name)
			}
		}

		// If no available tiles, need to backtrack
		if len(available) == 0 {
			if len(stack) == 0 {
				return nil, errors.New("no solution found - exhausted all possibilities")
			}

			// Pop from stack
			lastEntry := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			// Restore the grid region from snapshot
			restoreGridRegion(grid, lastEntry.GridSnapshot, lastEntry.OffsetX, lastEntry.OffsetY)

			// Restore rejection set and add the popped tile to it
			rejected = maps.Clone(lastEntry.RejectedBefore)
			rejected[lastEntry.Tile.Name] = true

			// Restore current position
			if len(stack) == 0 {
				if direction == LeftToRight {
					currentX = 0
				} else {
					currentX = width
				}
				currentY = startY
			} else {
				prevEntry := stack[len(stack)-1]
				if direction == LeftToRight {
					currentX = prevEntry.OffsetX + prevEntry.Tile.Exit.X
					currentY = prevEntry.OffsetY + prevEntry.Tile.Exit.Y
				} else {
					currentX = prevEntry.OffsetX + prevEntry.Tile.Entry.X
					currentY = prevEntry.OffsetY + prevEntry.Tile.Entry.Y
				}
			}

			continue
		}

		// Pick a random tile from available
		randomIndex := rand.Intn(len(available))
		tileName := available[randomIndex]
		tile := tiles[tileName]

		var offsetX, offsetY int
		var targetX, targetY int // The point we're moving toward (exit for LTR, entry for RTL)

		if direction == LeftToRight {
			// Align tile's ENTRY with current position
			offsetX = currentX - tile.Entry.X
			offsetY = currentY - tile.Entry.Y
			// Calculate EXIT in grid coordinates
			targetX = offsetX + tile.Exit.X
			targetY = offsetY + tile.Exit.Y
		} else {
			// Align tile's EXIT with current position
			offsetX = currentX - tile.Exit.X
			offsetY = currentY - tile.Exit.Y
			// Calculate ENTRY in grid coordinates
			targetX = offsetX + tile.Entry.X
			targetY = offsetY + tile.Entry.Y
		}

		// Check vertical bounds - tile must fit entirely
		if offsetY < 0 || offsetY+tile.Height > height {
			rejected[tileName] = true
			continue
		}

		// Check target Y is within bounds
		if targetY < 0 || targetY >= height {
			rejected[tileName] = true
			continue
		}

		// Horizontal bounds checking depends on direction
		if direction == LeftToRight {
			// Left edge must be >= 0
			if offsetX < 0 {
				rejected[tileName] = true
				continue
			}
			// Allow overhang on right only if exit is exactly at width
			if offsetX+tile.Width > width && targetX != width {
				rejected[tileName] = true
				continue
			}
		} else {
			// For RTL: first tile (at width) can overhang on right
			// Subsequent tiles must fit within grid
			if currentX == width {
				// Starting position - overhang on right is OK since we connect at width
			} else {
				// Subsequent tiles - right edge must be <= width
				if offsetX+tile.Width > width {
					rejected[tileName] = true
					continue
				}
			}
			// Allow overhang on left only if entry is exactly at 0
			if offsetX < 0 && targetX != 0 {
				rejected[tileName] = true
				continue
			}
		}

		// Snapshot the grid region before placing tile
		snapshot := snapshotGridRegion(grid, tile, offsetX, offsetY)

		// Valid placement - place the tile on the grid
		placeTileOnGrid(grid, tile, offsetX, offsetY)

		// Push to stack
		stack = append(stack, StackEntry{
			Tile:           tile,
			OffsetX:        offsetX,
			OffsetY:        offsetY,
			GridSnapshot:   snapshot,
			RejectedBefore: maps.Clone(rejected),
		})

		// Check success condition
		var success bool
		if direction == LeftToRight {
			success = targetX == width
		} else {
			success = targetX == 0
		}

		if success {
			return &Solution{
				Grid:      grid,
				Path:      stack,
				Waypoints: rebuildWaypoints(stack),
				Width:     width,
				Height:    height,
			}, nil
		}

		// Update current position to target (EXIT for LTR, ENTRY for RTL)
		currentX = targetX
		currentY = targetY

		// Reset rejection set for new position
		rejected = make(map[string]bool)
	}
}

// printGrid prints the grid to stdout.
func printGrid(grid [][]rune) {
	for _, row := range grid {
		fmt.Println(string(row))
	}
}

// printSolution prints the solution details.
func printSolution(solution *Solution) {
	fmt.Println("Solution found!")
	fmt.Println()
	printGrid(solution.Grid)
	fmt.Println()
	fmt.Println("Tiles used:")
	for i, entry := range solution.Path {
		fmt.Printf("  %d. %s at (%d,%d)\n", i+1, entry.Tile.Name, entry.OffsetX, entry.OffsetY)
	}
	fmt.Println()
	fmt.Println("Path waypoints:")
	for _, wp := range solution.Waypoints {
		fmt.Printf("  (%d,%d) %s [%s]\n", wp.GridX, wp.GridY, wp.Type, wp.TileName)
	}
}

func main() {
	// Command-line flags
	width := flag.Int("width", 20, "Grid width (path spans this horizontally)")
	height := flag.Int("height", 10, "Grid height")
	startY := flag.Int("start-y", 5, "Vertical start position (0 to height-1)")
	tilesPath := flag.String("tiles", "./tiles", "Path to tiles directory")
	rtl := flag.Bool("rtl", false, "Generate path from right to left (default: left to right)")
	flag.Parse()

	// Determine direction
	direction := LeftToRight
	directionName := "left-to-right"
	if *rtl {
		direction = RightToLeft
		directionName = "right-to-left"
	}

	// Load tiles
	tiles, err := loadAllTiles(*tilesPath)
	if err != nil {
		// Print errors but continue if some tiles loaded
		fmt.Fprintf(os.Stderr, "Warning: %v\n", err)
	}

	if len(tiles) == 0 {
		fmt.Fprintln(os.Stderr, "Error: no valid tiles loaded")
		os.Exit(1)
	}

	// Find minimum tile dimensions
	minTileWidth := -1
	minTileHeight := -1
	for _, tile := range tiles {
		if minTileWidth == -1 || tile.Width < minTileWidth {
			minTileWidth = tile.Width
		}
		if minTileHeight == -1 || tile.Height < minTileHeight {
			minTileHeight = tile.Height
		}
	}

	// Validate dimensions against minimum tile size
	if *width < minTileWidth {
		fmt.Fprintf(os.Stderr, "Error: width %d is less than minimum tile width %d\n", *width, minTileWidth)
		os.Exit(1)
	}
	if *height < minTileHeight {
		fmt.Fprintf(os.Stderr, "Error: height %d is less than minimum tile height %d\n", *height, minTileHeight)
		os.Exit(1)
	}

	// Validate startY is within bounds
	if *startY < 0 || *startY >= *height {
		fmt.Fprintf(os.Stderr, "Error: start-y %d is out of bounds (must be 0 to %d)\n", *startY, *height-1)
		os.Exit(1)
	}

	// Print configuration
	fmt.Println("Configuration:")
	fmt.Printf("  Tiles path:   %s\n", *tilesPath)
	fmt.Printf("  Tiles loaded: %d\n", len(tiles))
	fmt.Printf("  Min tile size: %d x %d\n", minTileWidth, minTileHeight)
	fmt.Printf("  Grid size:    %d x %d\n", *width, *height)
	fmt.Printf("  Start Y:      %d\n", *startY)
	fmt.Printf("  Direction:    %s\n", directionName)
	fmt.Println()

	// Build a solution
	solution, err := buildSolution(tiles, *width, *height, *startY, direction)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	printSolution(solution)
}