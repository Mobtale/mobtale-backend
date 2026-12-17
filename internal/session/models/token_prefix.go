package models

// TokenPrefix starts every SDK session token, so a route that takes either a
// session token or a partner secret can tell which it was sent.
const TokenPrefix = "mtk_"
