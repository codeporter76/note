package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strings"
	"time"
)

// 游戏常量
var (
	SOURCE_CHARS      = []rune{'D', 'U', 'C', 'A'}
	SWITCH_CHARS      = []rune{'p', 'q', 'd', 'b'}
	TRACK_CHARS       = []rune{'>', 'v', '<', '^'}
	DESTINATION_CHARS = "0123456789!@#$"
	EMPTY_CHARS       = []rune{'.'}
)

// 方向向量
type Direction struct {
	X int `json:"x"` // X 表示行 (上下)
	Y int `json:"y"` // Y 表示列 (左右)
}

var DIRECTIONS = map[rune]Direction{
	'>': {X: 0, Y: 1},  // 右 (列增加)
	'v': {X: 1, Y: 0},  // 下 (行增加)
	'<': {X: 0, Y: -1}, // 左 (列减少)
	'^': {X: -1, Y: 0}, // 上 (行减少)
	'D': {X: 0, Y: 1},  // 右 (起点)
	'U': {X: 1, Y: 0},  // 下 (起点)
	'C': {X: 0, Y: -1}, // 左 (起点)
	'A': {X: -1, Y: 0}, // 上 (起点)
}

// 道岔方向映射
var SWITCH_DIRECTIONS = map[rune][]rune{
	'p': {'>', 'v'}, // 右或下
	'q': {'v', '<'}, // 下或左
	'd': {'<', '^'}, // 左或上
	'b': {'^', '>'}, // 上或右
}

// 单元格类型
type CellType string

const (
	CellTypeSource      CellType = "source"
	CellTypeSwitch      CellType = "switch"
	CellTypeTrack       CellType = "track"
	CellTypeDestination CellType = "destination"
	CellTypeEmpty       CellType = "empty"
)

// 单元格结构
type Cell struct {
	Type        CellType     `json:"type"`
	Value       rune         `json:"-"`
	ValueString string       `json:"value_string"`
	X           int          `json:"x"`
	Y           int          `json:"y"`
	IsSwitch    bool         `json:"is_switch"`
	SwitchState int          `json:"switch_state"` // 道岔状态，0或1
	SwitchCells []SwitchCell `json:"switch_cell,omitempty"`
	Visible     bool         `json:"-"` // 是否可见（用于控制终点站显示）
}

type SwitchCell struct {
	Type        CellType `json:"type"`
	ValueString string   `json:"value_string"`
}

// 游戏设置
type GameSettings struct {
	Title                  string     `json:"title"`
	GameLengthInSeconds    int        `json:"game_length_in_seconds"`
	FitTestLengthInSeconds int        `json:"fit_test_length_in_seconds"`
	DestinationsInOrder    []string   `json:"destinations_in_order"`
	SuppressTimerAudio     bool       `json:"suppress_timer_audio"`
	ShowTime               bool       `json:"show_time"`
	HasTutorial            bool       `json:"has_tutorial"`
	Boards                 [][]string `json:"boards"`
}

// 游戏主类
type TrainOfThought struct {
	CurrentLevel        int           `json:"current_level"`
	Board               [][]Cell      `json:"board"`
	OriginalBoard       [][]Cell      `json:"original_board"`
	SolutionPaths       [][]Cell      `json:"solution_paths"`
	DestinationFraction float64       `json:"destination_fraction"`
	Settings            *GameSettings `json:"settings"`
}

// 初始化游戏设置
func getGameSettings() *GameSettings {
	var boards [][]string
	err := json.Unmarshal([]byte(boardJson), &boards)
	if err != nil {
		panic(err)
	}

	return &GameSettings{
		Title:                  "Train of Thought",
		GameLengthInSeconds:    120,
		FitTestLengthInSeconds: 150,
		DestinationsInOrder: []string{
			"4", "2", "7", "9", "6", "8", "0", "9_duo", "11_duo", "13_duo",
			"0_duo", "12_duo", "10_duo", "14_duo", "15",
		},
		SuppressTimerAudio: true,
		ShowTime:           true,
		HasTutorial:        true,
		Boards:             boards,
	}
}

// 创建新的游戏实例
func NewTrainOfThought() *TrainOfThought {
	rand.Seed(time.Now().UnixNano())
	game := &TrainOfThought{
		CurrentLevel:        1,
		Board:               make([][]Cell, 0),
		OriginalBoard:       make([][]Cell, 0),
		SolutionPaths:       make([][]Cell, 0),
		DestinationFraction: 0.5,
		Settings:            getGameSettings(),
	}
	return game
}

func (g *TrainOfThought) SetLevel(level int) {
	g.CurrentLevel = level
}

// 生成新关卡
func (g *TrainOfThought) GenBoard() [][]Cell {
	levelIndex := int(math.Min(float64(g.CurrentLevel-1), float64(len(g.Settings.Boards)-1)))
	levelTemplates := g.Settings.Boards[levelIndex]
	template := levelTemplates[rand.Intn(len(levelTemplates))]

	// 解析游戏板
	g.parseBoard(template)

	// 随机化关卡
	g.randomizeLevel()

	// 保存原始板子（用于重置）
	g.OriginalBoard = g.deepCopyBoard(g.Board)

	// 验证关卡是否可解
	if !g.validateLevel() {
		// 如果不可解，则重新生成
		fmt.Println("生成无效关卡，重新生成...")
		return g.GenBoard()
	}

	return g.Board
}

// 深拷贝游戏板
func (g *TrainOfThought) deepCopyBoard(board [][]Cell) [][]Cell {
	newBoard := make([][]Cell, len(board))
	for i := range board {
		newBoard[i] = make([]Cell, len(board[i]))
		copy(newBoard[i], board[i])
	}
	return newBoard
}

// 随机化关卡
func (g *TrainOfThought) randomizeLevel() {
	// 随机决定是否水平翻转
	if rand.Float64() > 0.5 {
		g.flipHorizontal()
	}

	// 随机决定是否垂直翻转
	if rand.Float64() > 0.5 {
		g.flipVertical()
	}

	// 打乱终点站
	g.shuffleDestinations()

	// 设置目的地显示比例
	fraction := 0.3 + (float64(g.CurrentLevel) * 0.05)
	g.setDestinationFraction(fraction)
}

// 游戏板向右旋转90°
func (g *TrainOfThought) rotateBoardRight() {
	boardLen := len(g.Board)
	colLen := len(g.Board[0])

	// 创建新的游戏板 (注意：旋转后行列数会交换)
	newBoard := make([][]Cell, colLen)
	for i := range newBoard {
		newBoard[i] = make([]Cell, boardLen)
	}

	// 旋转每个单元格的位置和值
	for i := range g.Board {
		for j := range g.Board[i] {
			// 计算旋转后的新位置
			newI := j
			newJ := boardLen - 1 - i

			// 复制单元格并更新坐标
			newBoard[newI][newJ] = g.Board[i][j]
			newBoard[newI][newJ].X = newI
			newBoard[newI][newJ].Y = newJ

			// 旋转单元格的值（方向）
			newBoard[newI][newJ].Value = g.rotateCharRight(g.Board[i][j].Value)
			newBoard[newI][newJ].ValueString = string(newBoard[newI][newJ].Value)
		}
	}

	g.Board = newBoard
}

// 水平翻转游戏板 (交换列)
func (g *TrainOfThought) flipHorizontal() {
	for i := range g.Board {
		row := g.Board[i]
		rowLen := len(row)
		// 反转行
		for j := 0; j < rowLen/2; j++ {
			k := rowLen - 1 - j
			row[j], row[k] = row[k], row[j]
		}

		// 更新所有cell的Y坐标和值
		for j := range row {
			row[j].Y = j // 更新Y坐标 (列)
			row[j].Value = g.mirrorHorizontal(row[j].Value)
		}

		g.Board[i] = row
	}
}

// 垂直翻转游戏板 (交换行)
func (g *TrainOfThought) flipVertical() {
	boardLen := len(g.Board)

	// 反转行顺序
	for i := 0; i < boardLen/2; i++ {
		k := boardLen - 1 - i
		g.Board[i], g.Board[k] = g.Board[k], g.Board[i]
	}

	// 更新所有cell的X坐标和值
	for i := range g.Board {
		for j := range g.Board[i] {
			g.Board[i][j].X = i // 更新X坐标 (行)
			g.Board[i][j].Value = g.mirrorVertical(g.Board[i][j].Value)
		}
	}
}

// 打乱终点站
func (g *TrainOfThought) shuffleDestinations() {
	needGenDestinations := true

	// 收集所有终点站
	var destinations []rune

	for i := range g.Board {
		for j := range g.Board[i] {
			if g.isDestination(g.Board[i][j].Value) {
				destinations = append(destinations, g.Board[i][j].Value)
				if g.Board[i][j].Value != '0' {
					needGenDestinations = false
				}
			}
		}
	}

	if len(destinations) == 0 {
		return
	}

	if needGenDestinations {
		for i := range destinations {
			destinations[i] = rune(DESTINATION_CHARS[int(math.Min(float64(i), float64(len(DESTINATION_CHARS)-1)))])
		}
	}

	// 打乱终点站
	g.shuffleArray(destinations)

	// 将打乱后的终点站放回板子
	index := 0
	for i := range g.Board {
		for j := range g.Board[i] {
			if g.isDestination(g.Board[i][j].Value) {
				g.Board[i][j].Value = destinations[index%len(destinations)]
				index++
			}
		}
	}
}

// 设置显示的目的地比例
func (g *TrainOfThought) setDestinationFraction(fraction float64) {
	g.DestinationFraction = math.Max(0, math.Min(1, fraction))

	// 收集所有终点站
	var destinations []*Cell
	for i := range g.Board {
		for j := range g.Board[i] {
			if g.isDestination(g.Board[i][j].Value) {
				destinations = append(destinations, &g.Board[i][j])
			}
		}
	}

	// 计算要隐藏的终点站数量
	visibleCount := int(math.Ceil(float64(len(destinations)) * g.DestinationFraction))

	// 打乱终点站数组
	g.shuffleCellArray(destinations)

	// 设置终点站是否可见
	for i, cell := range destinations {
		cell.Visible = i < visibleCount
	}
}

// 解析游戏板模板
func (g *TrainOfThought) parseBoard(template string) {
	g.Board = make([][]Cell, 0)
	g.SolutionPaths = make([][]Cell, 0)

	// 解析模板字符串
	rows := strings.Split(template, "/")
	for i, row := range rows {
		cells := make([]Cell, 0)
		for j, char := range row {
			cellType := g.getCellType(char)
			cell := Cell{
				Type:        cellType,
				Value:       char,
				X:           i, // X 表示行
				Y:           j, // Y 表示列
				IsSwitch:    g.isSwitch(char),
				SwitchState: 0,
				Visible:     true,
			}

			cells = append(cells, cell)
		}
		g.Board = append(g.Board, cells)
	}
}

// 验证关卡是否可解
func (g *TrainOfThought) validateLevel() bool {
	return g.seeWaypointLeaves()
}

// 分析关卡中的路径
func (g *TrainOfThought) seeWaypointLeaves() bool {
	visited := make(map[string]bool)
	var sources []Cell
	var destinations []Cell

	// 收集所有起点
	for i := range g.Board {
		for j := range g.Board[i] {
			if g.isSource(g.Board[i][j].Value) {
				sources = append(sources, g.Board[i][j])
			}
			if g.isDestination(g.Board[i][j].Value) {
				destinations = append(destinations, g.Board[i][j])
			}
		}
	}

	if len(sources) == 0 {
		return false
	}

	// 检查每个起点是否能到达终点
	for _, source := range sources {
		var leaves [][]Cell

		path := make([]Cell, 0)
		g.visitParents(source, visited, &path, &leaves)
		if len(leaves) < len(destinations) {
			return false
		}
	}

	return true
}

// 递归访问单元格
func (g *TrainOfThought) visitParents(cell Cell, visited map[string]bool, path *[]Cell, leaves *[][]Cell) bool {
	key := fmt.Sprintf("%d,%d", cell.X, cell.Y)

	if visited[key] {
		return false
	}
	visited[key] = true

	*path = append(*path, cell)

	if g.isDestination(cell.Value) {
		g.pushLeaf(leaves, *path)
		*path = (*path)[:len(*path)-1]
		return true
	}

	neighbors := g.getNeighbors(cell)
	canReach := false

	for _, neighbor := range neighbors {
		if g.visitParents(neighbor, visited, path, leaves) {
			canReach = true
		}
	}

	*path = (*path)[:len(*path)-1]
	return canReach
}

// 获取单元格的邻居
func (g *TrainOfThought) getNeighbors(cell Cell) []Cell {
	var neighbors []Cell
	directions := g.getOutgoingDirections(cell)

	for _, dir := range directions {
		nx := cell.X + dir.X
		ny := cell.Y + dir.Y

		if ny >= 0 && ny < len(g.Board[0]) && nx >= 0 && nx < len(g.Board) {
			neighbor := g.Board[nx][ny]
			neighbors = append(neighbors, neighbor)
		}
	}

	return neighbors
}

// 获取单元格的出站方向
func (g *TrainOfThought) getOutgoingDirections(cell Cell) []Direction {
	if g.isSwitch(cell.Value) {
		directions := SWITCH_DIRECTIONS[cell.Value]

		var dirList []Direction
		for _, dirV := range directions {
			dirList = append(dirList, DIRECTIONS[dirV])
		}
		return dirList
	}

	if g.isTrack(cell.Value) || g.isSource(cell.Value) {
		return []Direction{DIRECTIONS[cell.Value]}
	}

	return []Direction{}
}

// 辅助方法
func (g *TrainOfThought) getCellType(char rune) CellType {
	if g.isSource(char) {
		return CellTypeSource
	}
	if g.isSwitch(char) {
		return CellTypeSwitch
	}
	if g.isTrack(char) {
		return CellTypeTrack
	}
	if g.isDestination(char) {
		return CellTypeDestination
	}
	if g.isEmpty(char) {
		return CellTypeEmpty
	}
	return CellTypeEmpty
}

func (g *TrainOfThought) isSource(char rune) bool {
	for _, c := range SOURCE_CHARS {
		if c == char {
			return true
		}
	}
	return false
}

func (g *TrainOfThought) isSwitch(char rune) bool {
	for _, c := range SWITCH_CHARS {
		if c == char {
			return true
		}
	}
	return false
}

func (g *TrainOfThought) isTrack(char rune) bool {
	for _, c := range TRACK_CHARS {
		if c == char {
			return true
		}
	}
	return false
}

func (g *TrainOfThought) isDestination(char rune) bool {
	return strings.ContainsRune(DESTINATION_CHARS, char)
}

func (g *TrainOfThought) isEmpty(char rune) bool {
	for _, c := range EMPTY_CHARS {
		if c == char {
			return true
		}
	}
	return false
}

func (g *TrainOfThought) mirrorHorizontal(char rune) rune {
	switch char {
	case '>':
		return '<'
	case '<':
		return '>'
	case 'p':
		return 'q'
	case 'q':
		return 'p'
	case 'd':
		return 'b'
	case 'b':
		return 'd'
	// 起点字符的水平翻转
	case 'D': // 右 -> 左
		return 'C'
	case 'C': // 左 -> 右
		return 'D'
	default:
		return char
	}
}

func (g *TrainOfThought) mirrorVertical(char rune) rune {
	switch char {
	case 'v':
		return '^'
	case '^':
		return 'v'
	case 'p':
		return 'b'
	case 'd':
		return 'q'
	case 'q':
		return 'd'
	case 'b':
		return 'p'
	// 起点字符的垂直翻转
	case 'U': // 下 -> 上
		return 'A'
	case 'A': // 上 -> 下
		return 'U'
	default:
		return char
	}
}

// 向右旋转90度字符
func (g *TrainOfThought) rotateCharRight(char rune) rune {
	switch char {
	// 轨道字符的右旋转: > -> v -> < -> ^ -> >
	case '>': // 右 -> 下
		return 'v'
	case 'v': // 下 -> 左
		return '<'
	case '<': // 左 -> 上
		return '^'
	case '^': // 上 -> 右
		return '>'

	// 道岔字符的右旋转: p -> q -> d -> b -> p
	case 'p': // 右下 -> 下左
		return 'q'
	case 'q': // 下左 -> 左上
		return 'd'
	case 'd': // 左上 -> 上右
		return 'b'
	case 'b': // 上右 -> 右下
		return 'p'

	// 起点字符的右旋转: D -> U -> C -> A -> D
	case 'D': // 右 -> 下
		return 'U'
	case 'U': // 下 -> 左
		return 'C'
	case 'C': // 左 -> 上
		return 'A'
	case 'A': // 上 -> 右
		return 'D'

	// 其他字符（终点站、空格等）不变
	default:
		return char
	}
}

func (g *TrainOfThought) shuffleArray(arr []rune) {
	for i := len(arr) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		arr[i], arr[j] = arr[j], arr[i]
	}
}

func (g *TrainOfThought) shuffleCellArray(arr []*Cell) {
	for i := len(arr) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		arr[i], arr[j] = arr[j], arr[i]
	}
}

func (g *TrainOfThought) pushLeaf(leaves *[][]Cell, path []Cell) {
	keyPoints := make([]Cell, 0)

	for i, cell := range path {
		if i == 0 || i == len(path)-1 || g.isSwitch(cell.Value) {
			keyPoints = append(keyPoints, cell)
		}
	}

	*leaves = append(*leaves, keyPoints)
}

func (g *TrainOfThought) printBoard() {
	for _, row := range g.Board {
		for _, cell := range row {
			fmt.Print(string(cell.Value))
		}
		fmt.Println()
	}
	fmt.Println()
}

// 主函数示例
func main() {
	game := NewTrainOfThought()

	type PrintBoard struct {
		Cell   [][]Cell `json:"boards"`
		RowLen int      `json:"rowLen"`
		ColLen int      `json:"colLen"`
	}

	var printBoards []PrintBoard

	for i := 0; i < len(game.Settings.Boards); i++ {
		game.SetLevel(i + 1)
		board := game.GenBoard()

		// 输出关卡信息
		//fmt.Printf("Level %d:\n", game.CurrentLevel)

		for i1, row := range board {
			for i2, cell := range row {
				board[i1][i2].ValueString = string(cell.Value)
				if board[i1][i2].Type == CellTypeSwitch {
					board[i1][i2].SwitchCells = make([]SwitchCell, 0)
					for _, switchChar := range SWITCH_DIRECTIONS[board[i1][i2].Value] {
						switchCell := SwitchCell{
							Type:        game.getCellType(switchChar),
							ValueString: string(switchChar),
						}
						board[i1][i2].SwitchCells = append(board[i1][i2].SwitchCells, switchCell)
					}
				}
			}
		}

		// 将结果转换为JSON输出
		var printBoard PrintBoard
		printBoard.Cell = board
		printBoard.RowLen = len(board)
		printBoard.ColLen = len(board[0])

		printBoards = append(printBoards, printBoard)

		// 简化的文本输出
		//fmt.Println("游戏板:")
		//for _, row := range board {
		//	for _, cell := range row {
		//		fmt.Print(string(cell.Value))
		//	}
		//	fmt.Println()
		//}
		//fmt.Println()
	}

	buf := new(bytes.Buffer)
	encoder := json.NewEncoder(buf)
	encoder.SetEscapeHTML(false) // 关键设置
	encoder.SetIndent("", "  ")  // 设置缩进

	err := encoder.Encode(printBoards)
	if err != nil {
		panic(err)
	}
	fmt.Println(buf.String())

	err = os.WriteFile("levels.json", buf.Bytes(), 0644)
	if err != nil {
		panic(err)
	}

	fmt.Println("JSON 数据已成功写入 levels.json 文件")
}
