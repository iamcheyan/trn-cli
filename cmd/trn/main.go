package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"runtime"
	"strings"
	"time"
)

var version = "dev"
const host = "127.0.0.1"
const port = "47831"

type model struct { name, repo, revision, file, hash string; size int64 }
var models = map[string]model{
	"fast": {"TranslateGemma 4B Q4_K_M", "bullerwins/translategemma-4b-it-GGUF", "7c938465a870d8624bcfa98a8e4a3510053c19a8", "translategemma-4b-it-Q4_K_M.gguf", "7f7357c14abd9da4eb200b38b05da502cd6e10d7e1d403fbc9f78c19f3209b72", 2489909312},
	"quality": {"TranslateGemma 12B Q4_K_M", "bullerwins/translategemma-12b-it-GGUF", "d7d1d8cc4ff53d4bc883ef33eae3894f07833b63", "translategemma-12b-it-Q4_K_M.gguf", "9196d728812afbf5efc10b539298585725edc3a4ecc092c22fdde5bbaf41879e", 7300793664},
}
func main() { if err := run(os.Args[1:]); err != nil { fmt.Fprintln(os.Stderr, "错误：", err); os.Exit(1) } }
func run(args []string) error {
	if len(args) > 0 && args[0] == "update" {
		return runUpdate(args[1:])
	}
	if len(args)>0 { switch args[0] { case "--version", "version": fmt.Println("trn",version); return nil; case "models": keys:=[]string{"fast","quality"}; sort.Strings(keys); for _,key:=range keys {m:=models[key]; fmt.Printf("%s: %s (%s)\n",key,m.name,modelPath(key)) }; return nil; case "remove": key:=profile(args[1:]); _=stopServer(); e:=os.Remove(modelPath(key)); if errors.Is(e,os.ErrNotExist){fmt.Println("模型文件不存在");return nil}; return e; case "download": key:=profile(args[1:]); runtimePath,e:=ensureRuntime(); if e!=nil{return e}; modelFile,e:=ensureModel(key); if e==nil { fmt.Printf("推理运行时已就绪：%s\n模型已校验：%s\n",runtimePath,modelFile) }; return e; case "status": if healthy(){fmt.Println("本地翻译服务正在运行")}else{fmt.Println("本地翻译服务未运行")}; return nil; case "stop": return stopServer(); case "start": return startServer(profile(args[1:])) } }
	fs:=flag.NewFlagSet("trn",flag.ContinueOnError); target:=fs.String("t","","目标语言 zh、ja 或 en"); source:=fs.String("from","","源语言 zh、ja 或 en"); file:=fs.String("file","","UTF-8 输入文件"); fast:=fs.Bool("fast",false,"使用 TranslateGemma 4B（默认）"); quality:=fs.Bool("quality",false,"使用 TranslateGemma 12B"); noKana:=fs.Bool("no-kana",false,"不添加日语假名注音"); _=noKana
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "用法：trn -t zh|ja|en [选项] [文本]\n更新：trn update [--check]")
		fs.PrintDefaults()
	}
	if err:=fs.Parse(args);err!=nil{if errors.Is(err,flag.ErrHelp){return nil};return err}; if *target=="" {return errors.New("请指定 -t zh|ja|en")}; if !validLang(*target)||(*source!=""&&!validLang(*source)){return errors.New("语言代码仅支持 zh、ja、en")}; if *fast&&*quality{return errors.New("--fast 与 --quality 不能同时使用")}
	text:=strings.Join(fs.Args()," "); if *file!="" {b,e:=os.ReadFile(*file);if e!=nil{return e};text=string(b)} else if text=="" {st,_:=os.Stdin.Stat();if st!=nil&&st.Mode()&os.ModeCharDevice!=0{fmt.Fprint(os.Stderr,"文本：");b,e:=io.ReadAll(os.Stdin);if e!=nil{return e};text=string(b)}else{b,e:=io.ReadAll(os.Stdin);if e!=nil{return e};text=string(b)}}; if strings.TrimSpace(text)=="" {return errors.New("输入文本为空")}
	if *source=="" {*source=detect(text)}; if *source==*target{return errors.New("源语言与目标语言相同")};key:="fast";if *quality{key="quality"};if err:=startServer(key);err!=nil{return err}
	out,err:=translateLong(text,*source,*target);if err!=nil{return err};if *target=="ja"&&!*noKana{out=addKana(out,stdoutIsTerminal()&&os.Getenv("NO_COLOR")==""&&os.Getenv("TERM")!=""&&os.Getenv("TERM")!="dumb")};fmt.Println(out);return nil
}
func profile(args []string) string { for _,a:=range args {if a=="--quality" {return "quality"}};return "fast" }
func validLang(s string)bool{return s=="zh"||s=="ja"||s=="en"}
func detect(s string)string {for _,r:=range s {if r>=0x3040&&r<=0x30ff{return "ja"}};hasLatin,hasHan:=false,false;for _,r:=range s {if r>='A'&&r<='z'{hasLatin=true};if r>=0x4e00&&r<=0x9fff{hasHan=true}};if hasLatin&&!hasHan{return "en"};return "zh"}
func cacheRoot()string {if x:=os.Getenv("XDG_CACHE_HOME");x!=""{return filepath.Join(x,"trn","models")};if runtime.GOOS=="windows"&&os.Getenv("LOCALAPPDATA")!=""{return filepath.Join(os.Getenv("LOCALAPPDATA"),"trn","models")};h,_:=os.UserHomeDir();return filepath.Join(h,".cache","trn","models")}
func modelPath(key string)string {if p:=os.Getenv("TRN_MODEL_PATH");p!=""{return p};m:=models[key];return filepath.Join(cacheRoot(),key,m.file)}
func ensureModel(key string)(string,error){m,ok:=models[key];if !ok{return "",fmt.Errorf("未知模型档位 %q",key)};path:=modelPath(key);url:=fmt.Sprintf("https://huggingface.co/%s/resolve/%s/%s?download=true",m.repo,m.revision,m.file);if err:=downloadVerified(url,path,m.size,m.hash);err!=nil{return "",err};return path,nil}
func serverAddr()string {if p:=os.Getenv("TRN_PORT");p!=""{return host+":"+p};return host+":"+port}
func healthy()bool{c:=http.Client{Timeout:700*time.Millisecond};r,e:=c.Get("http://"+serverAddr()+"/health");if e!=nil{return false};defer r.Body.Close();return r.StatusCode==200}
func startServer(key string)error{bin,e:=ensureRuntime();if e!=nil{return e}; if healthy(){b,_:=os.ReadFile(filepath.Join(cacheRoot(),"server.profile"));if strings.TrimSpace(string(b))==key{return nil};_=stopServer();for i:=0;i<40&&healthy();i++{time.Sleep(100*time.Millisecond)};if healthy(){return errors.New("旧模型服务未能停止；请运行 trn stop 后重试")}};path,e:=ensureModel(key);if e!=nil{return e};threads:=runtime.NumCPU();if threads>8{threads=8};listenPort:=serverAddr()[strings.LastIndex(serverAddr(),":")+1:];cmd:=exec.Command(bin,"--host",host,"--port",listenPort,"--model",path,"--ctx-size","4096","--threads",fmt.Sprint(threads),"--jinja");cmd.Stdin=nil;cmd.Dir=filepath.Dir(bin);cmd.Env=append(os.Environ(),runtimeLibraryEnv(filepath.Dir(bin))...);logPath:=filepath.Join(cacheRoot(),key,"server.log");log,_:=os.OpenFile(logPath,os.O_CREATE|os.O_APPEND|os.O_WRONLY,0600);if log!=nil{cmd.Stdout=log;cmd.Stderr=log};setDetached(cmd);if e=cmd.Start();e!=nil{return e};pidPath:=filepath.Join(cacheRoot(),"server.pid");_=os.WriteFile(pidPath,[]byte(fmt.Sprint(cmd.Process.Pid)),0600);_=os.WriteFile(filepath.Join(cacheRoot(),"server.profile"),[]byte(key),0600);go cmd.Wait();for i:=0;i<600;i++{if healthy(){return nil};time.Sleep(500*time.Millisecond)};return fmt.Errorf("等待 llama-server 启动超时；查看 %s",logPath)}
type completionMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type completionRequest struct {
	Messages           []completionMessage `json:"messages"`
	ChatTemplateKwargs map[string]string   `json:"chat_template_kwargs"`
	Temperature        float64             `json:"temperature"`
	TopP               float64             `json:"top_p"`
	MaxTokens          int                 `json:"max_tokens"`
	Stream             bool                `json:"stream"`
}

func translationRequest(text, source, target string) completionRequest {
	return completionRequest{
		Messages: []completionMessage{{Role: "user", Content: text}},
		ChatTemplateKwargs: map[string]string{
			"source_lang_code": source,
			"target_lang_code": target,
		},
		Temperature: 0.3,
		TopP:        0.95,
		MaxTokens:   2200,
	}
}

func translate(text, source, target string) (string, error) {
	body, err := json.Marshal(translationRequest(text, source, target))
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest("POST", "http://"+serverAddr()+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: time.Hour}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("llama-server HTTP %d: %s", resp.StatusCode, data)
	}
	var value struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return "", err
	}
	if len(value.Choices) == 0 {
		return "", errors.New("模型没有返回译文")
	}
	return strings.TrimSpace(value.Choices[0].Message.Content), nil
}
func stopServer()error{b,e:=os.ReadFile(filepath.Join(cacheRoot(),"server.pid"));if e!=nil{fmt.Println("本地服务未运行");return nil};pid,e:=strconv.Atoi(strings.TrimSpace(string(b)));if e!=nil{return fmt.Errorf("本地服务 PID 文件无效：%w",e)};process,e:=os.FindProcess(pid);if e!=nil{return e};if e=process.Kill();e!=nil&&!errors.Is(e,os.ErrProcessDone){return e};_ = os.Remove(filepath.Join(cacheRoot(),"server.pid"));fmt.Println("已停止本地模型服务");return nil}

func stdoutIsTerminal()bool{st,e:=os.Stdout.Stat();return e==nil&&st.Mode()&os.ModeCharDevice!=0}
