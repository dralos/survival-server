package world

type Message struct {
	Type    string `json:"type"`
	Payload string `json:"payload"`
}

type ChunkRequest struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type ChunkResponse struct {
	X     int      `json:"x"`
	Y     int      `json:"y"`
	Tiles []uint16 `json:"tiles"`
}
