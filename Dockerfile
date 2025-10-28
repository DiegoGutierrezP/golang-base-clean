# Usa una imagen base de Go
FROM golang:1.25.1-alpine

# Establece el directorio de trabajo dentro del contenedor
WORKDIR /var/www/html

# Copia los archivos del proyecto al contenedor
COPY . .

# Verifica los archivos generados
RUN ls -la /var/www/html

# Descarga las dependencias del proyecto
RUN go mod download

# Compila la aplicación
RUN go build -o app ./cmd/app
RUN chmod +x app
# Expone el puerto 8080
EXPOSE 3090

# Comando por defecto para ejecutar la aplicación
CMD ["./app"]