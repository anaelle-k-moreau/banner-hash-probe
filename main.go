package main
import ("bufio"; "crypto/sha256"; "encoding/json"; "flag"; "fmt"; "net"; "os"; "strings"; "time")
func main() {
	quiet := flag.Bool("q", false, "quiet")
	flag.Parse()
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		conn, err := net.DialTimeout("tcp", strings.TrimSpace(sc.Text()), 2*time.Second)
		if err != nil { continue }
		b, _ := bufio.NewReader(conn).ReadString('\n'); conn.Close()
		if !*quiet { out, _ := json.Marshal(map[string]string{"banner": strings.TrimSpace(b), "sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(b)))}); fmt.Println(string(out)) }
	}
}