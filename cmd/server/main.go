package main

import (
	"encoding/json"
	"fmt"
	"html/template" //lib std de go que permite usar um arquivo html separado
	"log"
	"mime"
	"net/http" //biblioteca nativa do GO para lidar com http
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

// Os testes executam com cmd/server como diretório de trabalho, enquanto a
// aplicação normalmente é iniciada a partir da raiz do repositório.
var templates = loadTemplates()

func loadTemplates() *template.Template {
	templatePaths := [][]string{
		{"web/templates/edit.html", "web/templates/view.html"},
		{"../../web/templates/edit.html", "../../web/templates/view.html"},
	}

	var lastErr error
	for _, paths := range templatePaths {
		parsed, err := template.ParseFiles(paths...)
		if err == nil {
			return parsed
		}
		lastErr = err
	}

	panic(fmt.Sprintf("não foi possível carregar os templates: %v", lastErr))
}

type Page struct {
	Title string
	Body  []byte
}

type Msg struct {
	Body string
}

type Teste struct {
	Name string
	Body string
}

type URL struct {
	URL string
	NAME string
}

type Carta struct {
	Remetente    string `json:"remetente"` // sttuct tag avisa ao go que o nome do campo no json deve ser esse, caso não usar ele salva o nome definido no campo
	Destinatario string
	Corpo        string
	Local_Data   string
}

//ET10 - criar uma struct para que o downloadHandler consiga acessar a fila 
type Server struct{
	fila chan <- uuid.UUID
	jobsManager *JobsManager
}


// esse metodo chamado save tem "receiver(funciona semelhante ao this de c++)" que aponta para para p. não recebe parametros  e retorna um valor do tipo erro
func (p *Page) save() error {
	filename := p.Title + ".txt"
	// a função retorna erro por que esse é o padrão da função WriteFile
	// o 600 são as permissões em padrão octal(rw-------)
	return os.WriteFile(filename, p.Body, 0600)
}

// recebe como parametro o nome da pagina e retorna um ponteiro para a estrutura da pagina
// ou caso der errado retorna erro
func loadPage(title string) (*Page, error) {
	filename := title + ".txt"
	body, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return &Page{Title: title, Body: body}, nil
}

// função responsavel por controlar as requisições http
// w monta a resposta que é enviada para o navgeador
// r que represnta a requisição que chegou
func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hi There, I love %s!", r.URL.Path[1:])
}

func handler2(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hi There, I hate %d!", 2)
}

func renderTemplate(w http.ResponseWriter, tmpl string, p *Page) {
	err := templates.ExecuteTemplate(w, tmpl+".html", p)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	//maneira não otimizada carrega o template toda vez que a requisição é chamada
	/*t, err := template.ParseFiles("util/"+tmpl+ ".html")// le o conteudo do html e retorna um ponteirp *template.template
	if( err != nil){
		http.Error(w,err.Error(),http.StatusInternalServerError)
		return
	}

	err = t.Execute(w,p)
	if(err != nil){
		http.Error(w,err.Error(),http.StatusInternalServerError)
	}*/
}

// me permite acessar o conteudo que esta no txt
func viewHandler(w http.ResponseWriter, r *http.Request) {
	title := r.URL.Path[len("/view/"):]
	p, err := loadPage(title)
	if err != nil {
		http.Redirect(w, r, "/edit/"+title, http.StatusNotFound) //redireciona para a pagina de edit para que o conteudo possa ser adicionado
		return
	}
	//fmt.Fprintf(w,"<h1>%s</h1><div>%s</div>",p.Title,p.Body)Fprintf permite eu formatar uma string semelhante ao f"" de py
	renderTemplate(w, "view", p)
}

func editHandler(w http.ResponseWriter, r *http.Request) {
	title := r.URL.Path[len("/edit/"):]
	p, err := loadPage(title)
	if err != nil {
		p = &Page{Title: title}
	}
	renderTemplate(w, "edit", p)
}

func saveHandler(w http.ResponseWriter, r *http.Request) {
	title := r.URL.Path[len("/save/"):]
	body := r.FormValue("body")
	p := &Page{Title: title, Body: []byte(body)}
	p.save()
	http.Redirect(w, r, "/view/"+title, http.StatusFound) //redireciona o usaurio para o caminho view
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK) // essa função manda resposta definida nela
	fmt.Fprintln(w, "ok")
}

// exemplo de função usando o metodo post
func sendHandler(w http.ResponseWriter, r *http.Request) {
	nome := r.FormValue("nome") //em vez de pegar do metodo dessa vez pegamos o valor do corpo da requsição
	fmt.Fprintf(w, "Recebi o nome da peça %s", nome)
}

func cartaHandler(w http.ResponseWriter, r *http.Request) {
	var carta Carta
	dec := json.NewDecoder(r.Body) // new decoder retornar um decoder que le apartir de r, ele tem o seu próprio buffer "quero um decoder capar de ler json desse fluxo"
	err := dec.Decode(&carta)      // usa o decoder de newdecoder para preencher o objeto carta
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Fprintf(w, " a carta:%v", carta)
}

//ET10 - downloadHandler passa a ser parte de server 
func (s *Server) downloadHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1024) //ler até 1024 bytes do JSON
	
	fmt.Println("Server:Isolando a URL")
	var url URL                    // cria variavel que ira receber a requisição
	dec := json.NewDecoder(r.Body) // cria um decoder de json onde a fontes de dados é Body
	err := dec.Decode(&url)        // preenche a URL com os dados do JSON
	
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	fmt.Println("SERVER:Iniciando checagem da URL")
	err = checkUrl(url.URL)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	jobID := s.jobsManager.createNewJob(url.URL,url.NAME)

	//et9 - criamos o JOB e retornamos ele com 202	
	job, existe := s.jobsManager.getJob(jobID)

	if !existe {
		http.Error(w,"Error ao tentar recuperar job",http.StatusInternalServerError)
		return
	}
	
	//ET10-criamos um select com dois casos um onde a fila não esta cheia e o default retornando 503 quando a fila esta cheia
	select{
		case s.fila <- jobID: 
			//header representa os valores chaves-valores de um cabecalho https, o set permite alterar esse pares
			w.Header().Set("Content-Type","application/json")	
			w.WriteHeader(http.StatusAccepted)

			enc := json.NewEncoder(w)
			err = enc.Encode(job)

			if err != nil{
				log.Printf("Erro ao escrever a resposta:%v",err)
			}
		default:
			s.jobsManager.markJobFailed(jobID)
			http.Error(w,"Fila cheia; Tente novamente mais tarde",http.StatusServiceUnavailable)
			return
	}	
}

//ET13-TODO job usar o filepath absoluto corrigir isso pra evitar falha de segurança 
func (s *Server) getJobStatusHandler( w http.ResponseWriter, r *http.Request){
	jobID,err := uuid.Parse(r.PathValue("id"))
	
	if err != nil{
		http.Error(w,"ID Inválido",http.StatusBadRequest)
		return
	}
	
	job,existe := s.jobsManager.getJob(jobID)

	if !existe{
		http.Error(w,"Nenhum Job encontrado",http.StatusNotFound)
		return
	}
	
	w.Header().Set("Content-Type","application/json")	
	w.WriteHeader(http.StatusOK)

	enc := json.NewEncoder(w)
	err = enc.Encode(job)

	if err != nil{
		log.Printf("Erro ao escrever a resposta:%v",err)
	}

}

func (s *Server) getFileHandler(w http.ResponseWriter, r *http.Request){
	jobID,err := uuid.Parse(r.PathValue("id"))
	
	if err != nil{
		http.Error(w,"ID Inválido",http.StatusBadRequest)
		return
	}
	
	job,existe := s.jobsManager.getJob(jobID)

	if !existe{
		http.Error(w,"Nenhum Job encontrado",http.StatusNotFound)
		return
	}

	if job.Status != StatusCompleted{
		http.Error(w,"Arquivo inacessivel,tente novamente mais tarde",http.StatusConflict)
		return
	}
	//ET13-força a api a sempre oferecer o download ao inves de da opção de exibir se possivel 
	ext := filepath.Ext(job.Filepath)
	name := job.Name + ext	
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename":name},))

	http.ServeFile(w,r,job.Filepath)

}

func main() {

	mux := http.NewServeMux()    //cria um servermux proprio em vez de usar o http.defaultservermux
	
	//fila do worker
	queue := make(chan uuid.UUID,5)
	manager := NewJobManager()
	server := &Server{fila:queue,jobsManager: manager}
	go runWorker(queue,manager)

	mux.HandleFunc("/", handler) //diz que quando alguem acessar a raiz o sistema deve usar a função handler
	//http.HandleFunc("/",handler) exemplo usando o mux padrão global
	mux.HandleFunc("/view/", viewHandler)
	mux.HandleFunc("/edit/", editHandler)
	mux.HandleFunc("/save/", saveHandler)
	mux.HandleFunc("GET /health", healthHandler) // registra o endpoint get /health no server mu
	mux.HandleFunc("POST /enviar", sendHandler)
	mux.HandleFunc("POST /carta", cartaHandler)
	mux.HandleFunc("POST /api/downloads", server.downloadHandler)
	mux.HandleFunc("GET /api/downloads/{id}",server.getJobStatusHandler)
	mux.HandleFunc("GET /api/downloads/{id}/file",server.getFileHandler)
	log.Fatal(http.ListenAndServe(":8080", mux))
}
