# hot reload functionality to development
# this is similiar to the AstroJS's `npm run dev` command
air & browser-sync start \
  --files "./**/*.go, ./**/*.templ, static/**/*" \
  --port 3001 \
  --proxy "localhost:8081" \
  --middleware 'function(req, res, next) { \
    res.setHeader("Cache-Control", "no-cache, no-store, must-revalidate"); \
    return next(); \
  }'
