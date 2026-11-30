package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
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
	"runtime"
	"strings"
	"time"
)

const version = "0.3.0-go"
const host = "127.0.0.1"
const port = "47831"

type model struct { name, repo, revision, file, hash string; size int64 }
var models = map[string]model{
	"fast": {"TranslateGemma 4B Q4_K_M", "bullerwins/translategemma-4b-it-GGUF", "7c938465a870d8624bcfa98a8e4a3510053c19a8", "translategemma-4b-it-Q4_K_M.gguf", "7f7357c14abd9da4eb200b38b05da502cd6e10d7e1d403fbc9f78c19f3209b72", 2489909312},
	"quality": {"TranslateGemma 12B Q4_K_M", "bullerwins/translategemma-12b-it-GGUF", "d7d1d8cc4ff53d4bc883ef33eae3894f07833b63", "translategemma-12b-it-Q4_K_M.gguf", "9196d728812afbf5efc10b539298585725edc3a4ecc092c22fdde5bbaf41879e", 7300793664},
}
func main() { if err := run(os.Args[1:]); err != nil { fmt.Fprintln(os.Stderr, "错误：", err); os.Exit(1) } }
func run(args []string) error {
	if len(args)>0 { switch args[0] { case "--version", "version": fmt.Println("trn",version); return nil; case "models": keys:=[]string{"fast","quality"}; sort.Strings(keys); for _,key:=range keys {m:=models[key]; fmt.Printf("%s: %s (%s)\n",key,m.name,modelPath(key)) }; return nil; case "remove": key:=profile(args[1:]); _=stopServer(); e:=os.Remove(modelPath(key)); if errors.Is(e,os.ErrNotExist){fmt.Println("模型文件不存在");return nil}; return e; case "download": key:=profile(args[1:]); p,e:=ensureModel(key); if e==nil { fmt.Println("模型已校验：",p) }; return e; case "status": if healthy(){fmt.Println("本地翻译服务正在运行")}else{fmt.Println("本地翻译服务未运行")}; return nil; case "stop": return stopServer(); case "start": return startServer(profile(args[1:])) } }
	fs:=flag.NewFlagSet("trn",flag.ContinueOnError); target:=fs.String("t","","目标语言 zh、ja 或 en"); source:=fs.String("from","","源语言 zh、ja 或 en"); file:=fs.String("file","","UTF-8 输入文件"); fast:=fs.Bool("fast",false,"使用 TranslateGemma 4B（默认）"); quality:=fs.Bool("quality",false,"使用 TranslateGemma 12B"); noKana:=fs.Bool("no-kana",false,"不添加日语假名注音"); _=noKana
	if err:=fs.Parse(args);err!=nil{return err}; if *target=="" {return errors.New("请指定 -t zh|ja|en")}; if !validLang(*target)||(*source!=""&&!validLang(*source)){return errors.New("语言代码仅支持 zh、ja、en")}; if *fast&&*quality{return errors.New("--fast 与 --quality 不能同时使用")}
	text:=strings.Join(fs.Args()," "); if *file!="" {b,e:=os.ReadFile(*file);if e!=nil{return e};text=string(b)} else if text=="" {st,_:=os.Stdin.Stat();if st!=nil&&st.Mode()&os.ModeCharDevice!=0{fmt.Fprint(os.Stderr,"文本：");b,e:=io.ReadAll(os.Stdin);if e!=nil{return e};text=string(b)}else{b,e:=io.ReadAll(os.Stdin);if e!=nil{return e};text=string(b)}}; if strings.TrimSpace(text)=="" {return errors.New("输入文本为空")}
	if *source=="" {*source=detect(text)}; if *source==*target{return errors.New("源语言与目标语言相同")};key:="fast";if *quality{key="quality"};if err:=startServer(key);err!=nil{return err}
	out,err:=translateLong(text,*source,*target);if err!=nil{return err};if *target=="ja"&&!*noKana{out=addKana(out,stdoutIsTerminal()&&os.Getenv("NO_COLOR")==""&&os.Getenv("TERM")!=""&&os.Getenv("TERM")!="dumb")};fmt.Println(out);return nil
}
func profile(args []string) string { for _,a:=range args {if a=="--quality" {return "quality"}};return "fast" }
func validLang(s string)bool{return s=="zh"||s=="ja"||s=="en"}
func detect(s string)string {for _,r:=range s {if r>=0x3040&&r<=0x30ff{return "ja"}};hasLatin,hasHan:=false,false;for _,r:=range s {if r>='A'&&r<='z'{hasLatin=true};if r>=0x4e00&&r<=0x9fff{hasHan=true}};if hasLatin&&!hasHan{return "en"};return "zh"}
func cacheRoot()string {if x:=os.Getenv("XDG_CACHE_HOME");x!=""{return filepath.Join(x,"trn","models")};h,_:=os.UserHomeDir();return filepath.Join(h,".cache","trn","models")}
func modelPath(key string)string {if p:=os.Getenv("TRN_MODEL_PATH");p!=""{return p};m:=models[key];return filepath.Join(cacheRoot(),key,m.file)}
func ensureModel(key string)(string,error){m,ok:=models[key];if !ok{return "",fmt.Errorf("未知模型档位 %q",key)};path:=modelPath(key);if e:=os.MkdirAll(filepath.Dir(path),0700);e!=nil{return "",e};if verify(path,m){return path,nil};part:=path+".part";f,e:=os.OpenFile(part,os.O_CREATE|os.O_RDWR,0600);if e!=nil{return "",e};defer f.Close();st,_:=f.Stat();offset:=st.Size();if offset>=m.size{f.Truncate(0);offset=0};req,e:=http.NewRequest("GET",fmt.Sprintf("https://huggingface.co/%s/resolve/%s/%s?download=true",m.repo,m.revision,m.file),nil);if e!=nil{return "",e};if offset>0{req.Header.Set("Range",fmt.Sprintf("bytes=%d-",offset))};resp,e:=(&http.Client{Timeout:0}).Do(req);if e!=nil{return "",e};defer resp.Body.Close();if offset>0&&resp.StatusCode!=http.StatusPartialContent{f.Truncate(0);offset=0};if _,e=f.Seek(offset,io.SeekStart);e!=nil{return "",e};if _,e=io.Copy(f,resp.Body);e!=nil{return "",e};if e=f.Sync();e!=nil{return "",e};if !verify(part,m){return "",fmt.Errorf("模型文件大小或 SHA-256 不匹配，下载保留在 %s.part",path)};return path,os.Rename(part,path)}
func verify(path string,m model)bool{f,e:=os.Open(path);if e!=nil{return false};defer f.Close();st,e:=f.Stat();if e!=nil||st.Size()!=m.size{return false};h:=sha256.New();if _,e=io.Copy(h,f);e!=nil{return false};return hex.EncodeToString(h.Sum(nil))==m.hash}
func serverAddr()string {if p:=os.Getenv("TRN_PORT");p!=""{return host+":"+p};return host+":"+port}
func healthy()bool{c:=http.Client{Timeout:700*time.Millisecond};r,e:=c.Get("http://"+serverAddr()+"/health");if e!=nil{return false};defer r.Body.Close();return r.StatusCode==200}
func startServer(key string)error{bin:=os.Getenv("TRN_LLAMA_SERVER");if bin==""{bin="llama-server"};if _,e:=exec.LookPath(bin);e!=nil{return errors.New("缺少 llama-server。请安装 llama.cpp 并确保 llama-server 在 PATH 中；模型推理完全在本机进行")}; if healthy(){b,_:=os.ReadFile(filepath.Join(cacheRoot(),"server.profile"));if strings.TrimSpace(string(b))==key{return nil};_=stopServer();for i:=0;i<40&&healthy();i++{time.Sleep(100*time.Millisecond)};if healthy(){return errors.New("旧模型服务未能停止；请运行 trn stop 后重试")}};path,e:=ensureModel(key);if e!=nil{return e};threads:=runtime.NumCPU();if threads>8{threads=8};listenPort:=serverAddr()[strings.LastIndex(serverAddr(),":")+1:];cmd:=exec.Command(bin,"--host",host,"--port",listenPort,"--model",path,"--ctx-size","4096","--threads",fmt.Sprint(threads),"--jinja");cmd.Stdin=nil;logPath:=filepath.Join(cacheRoot(),key,"server.log");log,_:=os.OpenFile(logPath,os.O_CREATE|os.O_APPEND|os.O_WRONLY,0600);if log!=nil{cmd.Stdout=log;cmd.Stderr=log};setDetached(cmd);if e=cmd.Start();e!=nil{return e};pidPath:=filepath.Join(cacheRoot(),"server.pid");_=os.WriteFile(pidPath,[]byte(fmt.Sprint(cmd.Process.Pid)),0600);_=os.WriteFile(filepath.Join(cacheRoot(),"server.profile"),[]byte(key),0600);go cmd.Wait();for i:=0;i<600;i++{if healthy(){return nil};time.Sleep(500*time.Millisecond)};return fmt.Errorf("等待 llama-server 启动超时；查看 %s",logPath)}
func translate(text,source,target string)(string,error){payload:=map[string]any{"messages":[]any{map[string]any{"role":"user","content":[]any{map[string]string{"type":"text","source_lang_code":langName(source),"target_lang_code":langName(target),"text":text}}}},"temperature":0.3,"top_p":0.95,"max_tokens":2200,"stream":false};b,_:=json.Marshal(payload);req,e:=http.NewRequest("POST","http://"+serverAddr()+"/v1/chat/completions",bytes.NewReader(b));if e!=nil{return "",e};req.Header.Set("Content-Type","application/json");resp,e:=(&http.Client{Timeout:time.Hour}).Do(req);if e!=nil{return "",e};defer resp.Body.Close();data,_:=io.ReadAll(io.LimitReader(resp.Body,8<<20));if resp.StatusCode/100!=2{return "",fmt.Errorf("llama-server HTTP %d: %s",resp.StatusCode,data)};var value struct{Choices []struct{Message struct{Content string `json:"content"`} `json:"message"`} `json:"choices"`};if e=json.Unmarshal(data,&value);e!=nil{return "",e};if len(value.Choices)==0{return "",errors.New("模型没有返回译文")};return strings.TrimSpace(value.Choices[0].Message.Content),nil}
func langName(s string)string{switch s{case "zh":return "Chinese";case "ja":return "Japanese";default:return "English"}}
func stopServer()error{b,e:=os.ReadFile(filepath.Join(cacheRoot(),"server.pid"));if e!=nil{fmt.Println("本地服务未运行");return nil};pid:=strings.TrimSpace(string(b));if runtime.GOOS=="windows"{_ = exec.Command("taskkill","/PID",pid,"/T","/F").Run()}else{_ = exec.Command("kill",pid).Run()};_ = os.Remove(filepath.Join(cacheRoot(),"server.pid"));fmt.Println("已停止本地模型服务");return nil}

func stdoutIsTerminal()bool{st,e:=os.Stdout.Stat();return e==nil&&st.Mode()&os.ModeCharDevice!=0}
