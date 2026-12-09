// Package ui contains the literal Telegram UI copy shared with the Python implementation.
// Keep wording, HTML tags, punctuation, Unicode small caps, and keyboard order in sync with main.py.
package ui

import "strings"

const (
 DefaultCaption = "<b><i>» Hᴇʀᴇ ɪs ʏᴏᴜʀ ʟɪɴᴋ!</i></b>\n<b>» ᴄʟɪᴄᴋ ᴛʜᴇ ʙᴜᴛᴛᴏɴ ʙᴇʟᴏᴡ ᴛᴏ ᴘʀᴏᴄᴇᴇᴅ:</b>"
 DefaultButton = "• ᴄʟɪᴄᴋ ʜᴇʀᴇ •"
 DefaultStartText = "<i>✨ Welcome to <b>{bot_mention}</b>!\n\nChoose an option below to explore the available communities and get a fresh invite link.</i>"
 HomeText = "<b><u>ADDED CHATS</u></b>\n\n<i>Select any chat for links delivery. A fresh invite link will be created every time.</i>"
 ChatsRootText = "<b><u>CHATS</u></b>\n\n<i>Manage your added chats.</i>"
 LinksPostText = "<b><i>LINKS POST</i></b>\n\n<i>Edit caption, media, and button using the buttons below:</i>"
 AddChatText = "<b>ADD CHAT</b>\n\n<i>Tap Channel or Group to open Telegram's chat picker directly.</i>"
 StartSettingsText = "<b><u>START MESSAGE</u></b>\n\n<i>Customize your bot's start message using the following options.</i>"
 StartCaptionText = "<b><u>CAPTION</u></b>\n\n<i>Customize your bot's start message Caption.</i>"
 StartMediaText = "<b><u>MEDIA</u></b>\n\n<i>Include an image or GIF with your start message.</i>"
 StartButtonsText = "<b><u>START BUTTONS</u></b>\n\n<i>Customize buttons shown with your start message.</i>"
 AboutText = "<b><i>✨ ᴀʙᴏᴜᴛ ᴍᴇ</i></b>\n\n<i>{bot_mention} helps users find and join shared communities. Choose an option on Start to receive an invitation, then open it in Telegram and follow the steps. Private communities may require approval. If an invitation expires, return to the original link for a fresh one.</i>\n\n<b>✦ ɪɴғᴏʀᴍᴀᴛɪᴏɴ</b>\n<b>➤ ɴᴀᴍᴇ : {bot_mention}</b>\n<b>➤ ᴄʀᴇᴀᴛᴏʀ : ʏᴜᴛᴀ</b>\n<b>➤ ᴏᴡɴᴇʀ : 𝓚𝔂ᴏᴋᴏ</b>\n<b>➤ ᴍᴀᴅᴇ ғᴏʀ : {anime}</b>\n<b>➤ ᴠᴇʀsɪᴏɴ : ✧ ᴠ 0.1 ⚡</b>"
)

func SmallCaps(value string) string {
 const from = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
 const to = "ᴀʙᴄᴅᴇꜰɢʜɪᴊᴋʟᴍɴᴏᴘǫʀꜱᴛᴜᴠᴡxʏᴢᴀʙᴄᴅᴇꜰɢʜɪᴊᴋʟᴍɴᴏᴘǫʀꜱᴛᴜᴠᴡxʏᴢ"
 return strings.NewReplacer(
  "a", "ᴀ", "b", "ʙ", "c", "ᴄ", "d", "ᴅ", "e", "ᴇ", "f", "ꜰ", "g", "ɢ", "h", "ʜ", "i", "ɪ", "j", "ᴊ", "k", "ᴋ", "l", "ʟ", "m", "ᴍ", "n", "ɴ", "o", "ᴏ", "p", "ᴘ", "q", "ǫ", "r", "ʀ", "s", "ꜱ", "t", "ᴛ", "u", "ᴜ", "v", "ᴠ", "w", "ᴡ", "x", "x", "y", "ʏ", "z", "ᴢ",
  "A", "ᴀ", "B", "ʙ", "C", "ᴄ", "D", "ᴅ", "E", "ᴇ", "F", "ꜰ", "G", "ɢ", "H", "ʜ", "I", "ɪ", "J", "ᴊ", "K", "ᴋ", "L", "ʟ", "M", "ᴍ", "N", "ɴ", "O", "ᴏ", "P", "ᴘ", "Q", "ǫ", "R", "ʀ", "S", "ꜱ", "T", "ᴛ", "U", "ᴜ", "V", "ᴠ", "W", "ᴡ", "X", "x", "Y", "ʏ", "Z", "ᴢ",
 ).Replace(value)
}

func RenderAbout(botMention string) string {
 value := strings.ReplaceAll(AboutText, "{bot_mention}", botMention)
 return strings.ReplaceAll(value, "{anime}", `<a href="http://t.me/lexianime">Lexi Anime</a>`)
}
