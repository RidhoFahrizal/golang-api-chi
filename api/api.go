package api

import (
	"encoding/json"
	"net/http"

)

type CoinBalanceParams struct{
	username string
}

type CointBalanceResponse struct{
	Code int 
	Balance int64 
}


// Error resposne structure
type Error struct{
	Code int // ini adalah error code nya misal 200 400 atau apapun
	Message string 
}

