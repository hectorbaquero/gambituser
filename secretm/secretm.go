package secretm

import (
	"encoding/json"
	"fmt"

	"github.com/HectorBaquero/gambituser/awsgo"
	"github.com/HectorBaquero/gambituser/models"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

func GetSecret(nombre string) (models.SecretRDSJson, error) {
	var datoSecret models.SecretRDSJson
	fmt.Println("> Pido secreto " + nombre)

	svc := secretsmanager.NewFromConfig(awsgo.Cfg)
	clave, err := svc.GetSecretValue(awsgo.Ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(nombre),
	})

	if err != nil {
		fmt.Println(err.Error())
		return datoSecret, err
	}

	json.Unmarshal([]byte(*clave.SecretString), &datoSecret)
	fmt.Println("> Lectura de secreto exitosa" + nombre)
	return datoSecret, nil
}
