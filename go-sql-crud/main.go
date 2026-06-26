package main

import (
	"fmt"
	"log"

	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

type User struct {
	ID    int `gorm:"primaryKey"`
	Name  string
	Email string
}

func main() {
	fmt.Println("Go project is working!")

	connString := "sqlserver://sa:Sterna123@localhost:1433?database=myappdb"

	db, err := gorm.Open(sqlserver.Open(connString), &gorm.Config{})

	if err != nil {
		log.Fatal(err)
	}
	db.AutoMigrate(&User{})
	fmt.Println("Connected and table created successfully")

	// Create

	// user := User{
	// 	Name:  "Santhosh Kumar",
	// 	Email: " santhosh@gmail.com",
	// }

	// db.Create(&user)
	// fmt.Println("Data Inserted")

	// With User I/P


	// var name string
	// var email string

	// fmt.Println("Enter your Name: ")
	// fmt.Scanln(&name)

	// fmt.Println("Enter Email: ")
	// fmt.Scan(&email)

	// user := User{
	// 	Name:  name,
	// 	Email: email,
	// }
	// db.Create(&user)
	// fmt.Println("Succesfully Inserted", user.Name)

	// var name string
	// var email string

	// fmt.Println("Enter your Name: ")
	// fmt.Scanln(&name)

	// fmt.Println("Enter Email: ")
	// fmt.Scan(&email)

	// user := User{
	// 	Name:  name,
	// 	Email: email,
	// }
	// db.Create(&user)
	// fmt.Println("Succesfully Inserted", user.Name)

	//Read

	// var users []User
	// db.Find(&users)

	// fmt.Println("All Users -")

	// for _, v := range users {
	// 	fmt.Println(v.ID, v.Name, v.Email)
	// }

	// Read Indvidual Data

	// var u User
	// db.First(&u, 2)
	// db.Where("ID=?", 6).Find(&u)

	// fmt.Println(u.ID, u.Name, u.Email)

	//Update

	// var user User

	// db.First(&user, 6)
	// db.Model(&user).Update("Name", "Santhosh")

	//Update Multiple Fields

	// var user User

	// db.First(&user, 6)
	// db.Model(&user).Updates(User{
	// 	Name:  "Kirthik Kumar",
	// 	Email: "kirthik@gmail.com",
	// })

	// fmt.Println(user.ID)

	// Delete

	// var user User
	// db.First(&user, 6)
	// db.Delete(&user)
	// fmt.Println("Deleted Succesfully")
}
