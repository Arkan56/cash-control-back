package main

import (
	"cash-control/internal/config"
	"cash-control/internal/database"
	"cash-control/internal/handlers"
	"cash-control/internal/middleware"
	"fmt"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	var cfg *config.Config
	var err error
	const (
		admin_rol  = 1
		worker_rol = 2
	)
	cfg, err = config.Load()

	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	var pool *pgxpool.Pool
	pool, err = database.Connect(cfg.DatabaseURL)

	if err != nil {
		log.Fatal("Failde to connect to database:", err)
	}

	defer pool.Close()

	fmt.Println("API Server")
	var router *gin.Engine = gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.AllowedOrigin},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
	}))
	router.SetTrustedProxies(nil)
	router.GET("/", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message":  "it's ok",
			"databese": "connected",
		})
	})

	router.POST("/auth/login/user", handlers.LoginUserHandler(pool, cfg))

	api := router.Group("/api")
	api.Use(middleware.AuthMiddleware(cfg))

	admin := api.Group("/admin")
	admin.Use(middleware.AuthRolMiddleware(admin_rol))
	{
		admin.POST("/stores", handlers.CreateStoreHandler(pool))
		admin.POST("/vaults", handlers.CreateVaultHandler(pool))
		admin.GET("/vaults", handlers.GetAllVaultsHandler(pool))
		admin.POST("/users", handlers.CreateUserHandler(pool))
		admin.GET("/vaults/:id", handlers.GetAllVaultsByStoreIdHandler(pool))
		admin.PUT("/users/:userId/access", handlers.SyncUserAccessHandler(pool))
		admin.GET("/vaultsacces/:userId", handlers.GetVaultsAccesByUserId(pool))
		admin.GET("/storesacces/:userId", handlers.GetStoresAccesByUserId(pool))
		admin.GET("/stores", handlers.GetAllStoresHandler(pool))
		admin.GET("/users", handlers.GetAllUsersHandler(pool))
		admin.GET("/users/:userId", handlers.GetUserByIdHandler(pool))
		admin.POST("/amountcat", handlers.CreateAmountCategoryHandler(pool))
		admin.PATCH("/stores/:storeId", handlers.UpdateStoreHandler(pool))
		admin.GET("/stores/:storeId", handlers.GetStoreDetailById(pool))
		admin.PATCH("/users/:userId", handlers.UpdateUserHandler(pool))
	}

	core := api.Group("/core")
	core.Use(middleware.AuthRolMiddleware(admin_rol, worker_rol))
	{
		// Stores
		core.GET("/stores", handlers.GetStoresByUserId(pool))

		// Movements
		core.POST(
			"/movements/:vaultId",
			middleware.VaultAccessMiddleware(pool),
			handlers.CreateMovHandler(pool),
		)

		core.GET(
			"/movements/vault/:vaultId",
			middleware.VaultAccessMiddleware(pool),
			handlers.GetAllMovsHandler(pool),
		)

		// Vaults
		core.GET(
			"/vaults/:vaultId",
			middleware.VaultAccessMiddleware(pool),
			handlers.GetVaultById(pool),
		)

		core.GET(
			"/store/vaults/:storeId",
			middleware.StoreAccessMiddleware(pool),
			handlers.GetVaultsByStoreUserId(pool),
		)

		core.GET("/vaults", handlers.GetVaultsByUserId(pool))

		// Transfers
		core.POST(
			"/vaults/:vaultId/transfers",
			middleware.VaultAccessMiddleware(pool),
			handlers.CreateTransferHandler(pool),
		)

		core.GET(
			"/vaults/:vaultId/transfers",
			middleware.VaultAccessMiddleware(pool),
			handlers.GetTransfersByVaultIdHandler(pool),
		)

		core.PATCH(
			"/transfers/:id/cancel",
			handlers.CancelTransferHandler(pool),
		)

		core.PATCH(
			"/transfers/:id/approve",
			handlers.ApproveTransferHandler(pool),
		)

		core.PATCH(
			"/transfers/:id/reject",
			handlers.RejectTransferHandler(pool),
		)

		// Amount categories
		core.GET("/amountcat", handlers.GetAllamountCategoriesHandler(pool))
	}
	router.Run(":" + cfg.Port)

}
