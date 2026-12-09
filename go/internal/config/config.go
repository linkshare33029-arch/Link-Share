package config

import ("fmt";"os";"strconv";"strings")
type Config struct { BotToken string; MongoURI string; Database string; Port string; PublicURL string; WebhookSecret string; OwnerIDs map[int64]struct{} }
func Load()(Config,error){
 c:=Config{BotToken:strings.TrimSpace(os.Getenv("BOT_TOKEN")),MongoURI:strings.TrimSpace(os.Getenv("URI")),Database:strings.TrimSpace(os.Getenv("DB_NAME")),Port:strings.TrimSpace(os.Getenv("PORT")),PublicURL:strings.TrimRight(strings.TrimSpace(os.Getenv("RENDER_EXTERNAL_URL")),"/"),WebhookSecret:strings.TrimSpace(os.Getenv("WEBHOOK_SECRET")),OwnerIDs:map[int64]struct{}{}}
 if c.Database==""{c.Database="link_share"};if c.Port==""{c.Port="10000"};if c.BotToken==""{return c,fmt.Errorf("BOT_TOKEN must be configured")};if c.MongoURI==""{return c,fmt.Errorf("URI must be configured")}
 vals:=[]string{os.Getenv("OWNER_ID"),os.Getenv("OWNER_IDS")};for _,e:=range os.Environ(){p:=strings.SplitN(e,"=",2);if len(p)==2&&strings.HasPrefix(p[0],"OWNER_ID_"){if _,err:=strconv.Atoi(strings.TrimPrefix(p[0],"OWNER_ID_"));err==nil{vals=append(vals,p[1])}}}
 for _,v:=range vals{for _,part:=range strings.Split(v,","){part=strings.TrimSpace(part);if part==""{continue};id,e:=strconv.ParseInt(part,10,64);if e!=nil||id<=0{return c,fmt.Errorf("invalid owner ID %q",part)};c.OwnerIDs[id]=struct{}{}}}
 if len(c.OwnerIDs)==0{return c,fmt.Errorf("at least one owner ID is required")};if _,e:=strconv.Atoi(c.Port);e!=nil{return c,fmt.Errorf("invalid PORT: %w",e)};return c,nil
}
