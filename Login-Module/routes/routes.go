package routes

import (
	"net/http"

	"Login-Module/controllers"
	"Login-Module/repositories"
	"Login-Module/services"
	"Login-Module/utils"
)

func SetupRoutes() {

	// ===== AUTH =====
	authService := services.AuthService{}
	authController := controllers.AuthController{
		Service: authService,
	}

	// ===== TRANSACTION =====
	txService := services.TransactionService{
		UserRepo: repositories.UserRepository{},
		TxRepo:   repositories.TransactionRepository{},
	}

	txController := controllers.TransactionController{
		Service: txService,
	}

	// ===== ADMIN =====
	adminService := services.AdminService{
		UserRepo: repositories.UserRepository{},
	}

	adminController := controllers.AdminController{
		Service: adminService,
	}

	// ===== USER (FIXED) =====
	userController := &controllers.UserController{
		UserRepo: repositories.UserRepository{},
	}

	// File Import
	fileService := services.FileService{
		UserRepo: repositories.UserRepository{},
	}

	fileController := controllers.FileController{
		Service: fileService,
	}

	http.HandleFunc("/upload-pdf", utils.JWTMiddleware(fileController.UploadFile))

	// ===== ROUTES =====

	http.HandleFunc("/register", authController.Register)
	http.HandleFunc("/login", authController.Login)
	http.HandleFunc("/forgot-password", authController.ForgotPassword)
	http.HandleFunc("/verify-otp", authController.VerifyOTP)
	http.HandleFunc("/reset-password", authController.ResetPassword)

	http.HandleFunc("/transfer", utils.JWTMiddleware(txController.Transfer))
	http.HandleFunc("/transactions", utils.JWTMiddleware(txController.History))

	http.HandleFunc("/profile", utils.JWTMiddleware(userController.Profile))
	http.HandleFunc("/delete", utils.JWTMiddleware(userController.Delete))

	http.HandleFunc("/admin/delete", utils.JWTMiddleware(adminController.DeleteUser))
	http.HandleFunc("/admin/deactivate", utils.JWTMiddleware(adminController.DeactivateUser))
	http.HandleFunc("/admin/users", utils.JWTMiddleware(adminController.GetUsers))
	http.HandleFunc("/update-profile", utils.JWTMiddleware(userController.UpdateProfile))
	http.HandleFunc("/change-password", utils.JWTMiddleware(authController.ChangePassword))
}
