# Desafio Stress Test

## Configuração

Para rodar o projeto, siga os passos abaixo:

1. Clone o repositório para o seu ambiente local:
   ```sh
   git clone https://github.com/lucasmoraes2/stress-test-challenge.git
   ```
2. Abra um terminal na raiz do projeto.

3. Execute o seguinte comando para gerar a imagem docker da aplicação

   ```sh
   docker build -t go-stress-test .
   ```

4. Execute o seguinte comando para executar a imagem docker da aplicação
   ```sh
   docker run go-stress-test --url=https://www.google.com --requests=100 --concurrency=10
   ```
