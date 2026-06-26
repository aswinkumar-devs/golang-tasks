package protocol


type Command string

const (
	CmdHeartbeat Command = "01"
	CmdWelcome   Command = "02"
	CmdResponse  Command = "03"

	CmdLogin   Command = "04"
	CmdKeyIn   Command = "05"
	CmdKeyOut  Command = "06"
	CmdLogout  Command = "07"
)

type TCPMessage struct {
	ID   string  `json:"id"`   // message tracking
	Code Command `json:"code"` // type-safe command
	Data string  `json:"data"` // can upgrade later
	Time string  `json:"time"`
}