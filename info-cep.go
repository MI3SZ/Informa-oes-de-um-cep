package main

import (
	"io"
	"net/http"
)

var (
	url = "https://viacep.com.br/ws/89057275/json/" // URL da API que recebera a requisicao. 89057275 é o cep consultado que pode ser alterado
)

func main() {
	req, _ := http.NewRequest("GET", url, nil)         // Cria a requisicao
	req.Header.Add("Content-Type", "application/json") // Adiciona os headers
	req.Header.Add("Accept", "application/json")       // Adiciona os headers
	res, _ := http.DefaultClient.Do(req)               // Envia a requisicao e recebe a resposta
	resBody, _ := io.ReadAll(res.Body)                 // Le o corpo (body) da resposta em json
	println(string(resBody))                           // Pega a resposta (em bytes) converte pra string e printa na tela
}

//Cria uma requisição HTTP GET para a API do ViaCEP.
//Adiciona headers.
//Envia a requisição.
//Lê a resposta em JSON.
//Imprime no console.
