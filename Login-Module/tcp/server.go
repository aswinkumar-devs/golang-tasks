package tcp

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"os"
	"time"

	"Login-Module/config"
	"Login-Module/protocol"
	"Login-Module/security"
	"Login-Module/utils"

	"go.mongodb.org/mongo-driver/bson"
)

// -------------------------------
// Client Session Structure
// -------------------------------
type ClientSession struct {
	User          string
	LoggedIn      bool
	LastHeartbeat time.Time
	State         string
}

// -------------------------------
// Start TCP Server
// -------------------------------
func StartTCPServer(port string) {

	key := []byte(os.Getenv("TCP_SECRET_KEY"))

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		utils.Logger.Fatal("TCP Server Error:", err)
	}

	utils.Logger.Println("TCP Server started on port", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			utils.Logger.Println("Accept error:", err)
			continue
		}

		go handleConnection(conn, key)
	}
}

// -------------------------------
// Handle Each Client
// -------------------------------
func handleConnection(conn net.Conn, key []byte) {
	defer conn.Close()

	utils.Logger.Println("Client connected:", conn.RemoteAddr())

	session := &ClientSession{
		LastHeartbeat: time.Now(),
	}

	go monitorHeartbeat(conn, session)

	for {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))

		var length int32
		if err := binary.Read(conn, binary.BigEndian, &length); err != nil {
			utils.Logger.Println("Length read error:", err)
			return
		}

		if length <= 0 || length > 4096 {
			utils.Logger.Println("Invalid length:", length)
			return
		}

		data := make([]byte, length)
		if _, err := io.ReadFull(conn, data); err != nil {
			utils.Logger.Println("Payload read error:", err)
			return
		}

		receivedAt := time.Now()

		decrypted, err := security.Decrypt(data, key)
		if err != nil {
			utils.Logger.Println("Decrypt error:", err)
			return
		}

		var msg protocol.TCPMessage
		if err := json.Unmarshal(decrypted, &msg); err != nil {
			utils.Logger.Println("JSON error:", err)
			return
		}

		utils.Logger.Println("Received:", msg)

		response := processMessage(msg, session, conn)

		encryptedResp, err := sendResponse(conn, response, key)
		if err != nil {
			utils.Logger.Println("Send error:", err)
			return
		}

		respondedAt := time.Now()

		logToDB(conn, msg, response, data, encryptedResp, receivedAt, respondedAt, session)
	}
}

// -------------------------------
// Heartbeat Monitor
// -------------------------------
func monitorHeartbeat(conn net.Conn, session *ClientSession) {

	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if time.Since(session.LastHeartbeat) > 30*time.Second {
			utils.Logger.Println("Heartbeat timeout:", conn.RemoteAddr())
			conn.Close()
			return
		}
	}
}

// -------------------------------
// Send Response (FIXED)
// -------------------------------
func sendResponse(conn net.Conn, msg protocol.TCPMessage, key []byte) ([]byte, error) {

	respBytes, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}

	encryptedResp, err := security.Encrypt(respBytes, key)
	if err != nil {
		return nil, err
	}

	if err := binary.Write(conn, binary.BigEndian, int32(len(encryptedResp))); err != nil { // Packet
		return nil, err
	}

	written, err := conn.Write(encryptedResp)
	if err != nil {
		return nil, err
	}

	if written != len(encryptedResp) {
		return nil, io.ErrShortWrite
	}

	return encryptedResp, nil
}

// -------------------------------
// BUSINESS LOGIC
// -------------------------------
func processMessage(msg protocol.TCPMessage, session *ClientSession, conn net.Conn) protocol.TCPMessage {

	now := time.Now().Format(time.RFC3339)

	switch msg.Code {

	case protocol.CmdHeartbeat:
		session.LastHeartbeat = time.Now()
		return success("HEARTBEAT ACK", "01", now)

	case protocol.CmdLogin:

		if session.LoggedIn {
			return errorResp("Already logged in", now)
		}

		if !isValidUser(msg.Data) {
			return errorResp("Invalid User", now)
		}

		session.LoggedIn = true
		session.User = msg.Data
		session.State = "LOGGED_IN"

		saveSession(session, conn)

		return success("LOGIN SUCCESS: "+msg.Data, "04", now)

	case protocol.CmdKeyIn:

		if session.State != "LOGGED_IN" {
			return errorResp("Login required before KeyIn", now)
		}

		session.State = "KEYED_IN"
		updateSession(session)

		return success("KEY IN RECORDED", "05", now)

	case protocol.CmdKeyOut:

		if session.State != "KEYED_IN" {
			return errorResp("KeyIn required before KeyOut", now)
		}

		session.State = "KEYED_OUT"
		updateSession(session)

		return success("KEY OUT RECORDED", "06", now)

	case protocol.CmdLogout:

		if session.State != "KEYED_OUT" {
			return errorResp("KeyOut required before Logout", now)
		}

		user := session.User

		session = &ClientSession{} // reset cleanly
		deleteSession(user)

		return success("LOGOUT SUCCESS: "+user, "07", now)

	default:
		return errorResp("INVALID COMMAND", now)
	}
}

// -------------------------------
// LOGGING (FIXED USER ISSUE)
// -------------------------------
func logToDB(
	conn net.Conn,
	req protocol.TCPMessage,
	resp protocol.TCPMessage,
	encReq []byte,
	encResp []byte,
	receivedAt time.Time,
	respondedAt time.Time,
	session *ClientSession,
) {

	if req.Code == protocol.CmdHeartbeat {
		return
	}

	user := session.User
	if req.Code == protocol.CmdLogin {
		user = req.Data
	}
	if user == "" {
		user = "UNKNOWN"
	}

	col := config.DB.Collection("tcp_logs")

	doc := bson.M{
		"user":        user,
		"client_addr": conn.RemoteAddr().String(),
		"status":      resp.Code,

		"request": bson.M{
			"raw":       base64.StdEncoding.EncodeToString(encReq),
			"decrypted": req,
		},
		"response": bson.M{
			"raw":       base64.StdEncoding.EncodeToString(encResp),
			"decrypted": resp,
		},

		"received_at":  receivedAt,
		"responded_at": respondedAt,
	}

	if _, err := col.InsertOne(context.TODO(), doc); err != nil {
		utils.Logger.Println("DB log error:", err)
	}
}

// -------------------------------
// USER VALIDATION (DEBUG ADDED)
// -------------------------------
func isValidUser(username string) bool {

	col := config.DB.Collection("users")

	filter := bson.M{
		"name":       username,
		"is_active":  true,
		"is_deleted": false,
	}

	var result bson.M
	err := col.FindOne(context.TODO(), filter).Decode(&result)

	if err != nil {
		utils.Logger.Println("User validation failed:", username, err)
		return false
	}

	return true
}

// -------------------------------
// SESSION STORAGE
// -------------------------------
func saveSession(session *ClientSession, conn net.Conn) {

	col := config.DB.Collection("user_sessions")

	doc := bson.M{
		"user":             session.User,
		"status":           session.State,
		"client_addr":      conn.RemoteAddr().String(),
		"last_action_time": time.Now(),
	}

	if _, err := col.InsertOne(context.TODO(), doc); err != nil {
		utils.Logger.Println("Save session error:", err)
	}
}

func updateSession(session *ClientSession) {

	col := config.DB.Collection("user_sessions")

	_, err := col.UpdateOne(
		context.TODO(),
		bson.M{"user": session.User},
		bson.M{
			"$set": bson.M{
				"status":           session.State,
				"last_action_time": time.Now(),
			},
		},
	)

	if err != nil {
		utils.Logger.Println("Update session error:", err)
	}
}

func deleteSession(user string) {

	col := config.DB.Collection("user_sessions")

	if _, err := col.DeleteOne(context.TODO(), bson.M{"user": user}); err != nil {
		utils.Logger.Println("Delete session error:", err)
	}
}

// -------------------------------
// HELPERS
// -------------------------------
func success(msg, code, now string) protocol.TCPMessage {
	return protocol.TCPMessage{
		Code: protocol.Command(code),
		Data: msg,
		Time: now,
	}
}

func errorResp(msg, now string) protocol.TCPMessage {
	return protocol.TCPMessage{
		Code: "98", // 98 For Invalid Activities
		Data: msg,
		Time: now,
	}
}
