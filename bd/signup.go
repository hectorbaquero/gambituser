package bd

import (
	"fmt"

	"github.com/HectorBaquero/gambituser/models"
	"github.com/HectorBaquero/gambituser/tools"
)

func SingUp(sig models.SignUp) error {
	fmt.Println("Comienza Registro")

	err := Dbconection()
	if err != nil {
		return err
	}
	defer Db.Close()

	sentencia := "INSERT INTO users (User_Email, User_UUID, User_DateAdd) VALUES ('" + sig.UserEmail + "','" + sig.UserUUID + "','" + tools.FechaMySql() + "')"
	fmt.Println(sentencia)

	_, err = Db.Exec(sentencia)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	fmt.Println("SignUp > Ejecución Exitosa")
	return nil
}
