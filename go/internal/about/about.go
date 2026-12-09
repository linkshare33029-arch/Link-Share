package about

import "html"

const defaultText = "<b><i>✨ ᴀʙᴏᴜᴛ ᴍᴇ</i></b>\n\n<i>{bot_mention} helps users find and join shared communities. Choose an option on Start to receive an invitation, then open it in Telegram and follow the steps. Private communities may require approval. If an invitation expires, return to the original link for a fresh one.</i>\n\n<b>✦ ɪɴғᴏʀᴍᴀᴛɪᴏɴ</b>\n<b>➤ ɴᴀᴍᴇ : {bot_mention}</b>\n<b>➤ ᴄʀᴇᴀᴛᴏʀ : ʏᴜᴛᴀ</b>\n<b>➤ ᴏᴡɴᴇʀ : 𝓚𝔂ᴏᴋᴏ</b>\n<b>➤ ᴍᴀᴅᴇ ғᴏʀ : {anime}</b>\n<b>➤ ᴠᴇʀsɪᴏɴ : ✧ ᴠ 0.1 ⚡</b>"

func Render(botName, username string) string {
 name:=html.EscapeString(botName); mention:=name
 if username!="" { mention="<a href=\"https://t.me/"+html.EscapeString(username)+"\">"+name+"</a>" }
 value:=defaultText
 value=strings.ReplaceAll(value,"{bot_mention}",mention)
 value=strings.ReplaceAll(value,"{anime}",`<a href="http://t.me/lexianime">Lexi Anime</a>`)
 return value
}
