package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	events "github.com/aws/aws-lambda-go/events"
	lambda "github.com/aws/aws-lambda-go/lambda"

	"github.com/HectorBaquero/gambituser/awsgo"
	"github.com/HectorBaquero/gambituser/bd"
	"github.com/HectorBaquero/gambituser/models"
)

func main() {
	lambda.Start(ejecutoLambda)
}

func ejecutoLambda(ctx context.Context, event events.CognitoEventUserPoolsPostAuthentication) (events.CognitoEventUserPoolsPostAuthentication, error) {
	awsgo.InicializoAWS()
	if !validoParametros() {
		fmt.Println("Error en los parametros. debe enviar el parametro 'SecretRDS'")
		err := errors.New("Error en los parametros. debe enviar el parametro 'SecretRDS'")
		return event, err
	}

	var datos models.SignUp

	for row, att := range event.Request.UserAttributes {
		switch row {
		case "email":
			datos.UserEmail = att
			fmt.Println("Email = " + datos.UserEmail)
		case "sub":
			datos.UserUUID = att
			fmt.Println("User id = " + datos.UserUUID)
		}
	}

	err := bd.ReadSecret()

	if err != nil {
		fmt.Println("Erro al leer el secreto" + err.Error())
		return event, err
	}

	err = bd.SingUp(datos)
	return event, err

}

func validoParametros() bool {
	var traeParametro bool
	_, traeParametro = os.LookupEnv("SecretRDS")
	return traeParametro
}
