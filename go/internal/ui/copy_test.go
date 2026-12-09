package ui

import "testing"

func TestPythonUIStringsRemainExact(t *testing.T) {
 cases:=map[string]string{
  "default caption":DefaultCaption,
  "default button":DefaultButton,
  "start default":DefaultStartText,
  "home":HomeText,
  "links post":LinksPostText,
  "about":AboutText,
 }
 want:=map[string]string{
  "default caption":"<b><i>» Hᴇʀᴇ ɪs ʏᴏᴜʀ ʟɪɴᴋ!</i></b>\n<b>» ᴄʟɪᴄᴋ ᴛʜᴇ ʙᴜᴛᴛᴏɴ ʙᴇʟᴏᴡ ᴛᴏ ᴘʀᴏᴄᴇᴇᴅ:</b>",
  "default button":"• ᴄʟɪᴄᴋ ʜᴇʀᴇ •",
  "start default":"<i>✨ Welcome to <b>{bot_mention}</b>!\n\nChoose an option below to explore the available communities and get a fresh invite link.</i>",
  "home":"<b><u>ADDED CHATS</u></b>\n\n<i>Select any chat for links delivery. A fresh invite link will be created every time.</i>",
  "links post":"<b><i>LINKS POST</i></b>\n\n<i>Edit caption, media, and button using the buttons below:</i>",
  "about":"<b><i>✨ ᴀʙᴏᴜᴛ ᴍᴇ</i></b>\n\n<i>{bot_mention} helps users find and join shared communities. Choose an option on Start to receive an invitation, then open it in Telegram and follow the steps. Private communities may require approval. If an invitation expires, return to the original link for a fresh one.</i>\n\n<b>✦ ɪɴғᴏʀᴍᴀᴛɪᴏɴ</b>\n<b>➤ ɴᴀᴍᴇ : {bot_mention}</b>\n<b>➤ ᴄʀᴇᴀᴛᴏʀ : ʏᴜᴛᴀ</b>\n<b>➤ ᴏᴡɴᴇʀ : 𝓚𝔂ᴏᴋᴏ</b>\n<b>➤ ᴍᴀᴅᴇ ғᴏʀ : {anime}</b>\n<b>➤ ᴠᴇʀsɪᴏɴ : ✧ ᴠ 0.1 ⚡</b>",
 }
 for name,got:=range cases{if got!=want[name]{t.Errorf("%s copy mismatch\n got: %q\nwant: %q",name,got,want[name])}}
}
func TestSmallCapsLabels(t *testing.T){
 if got:=SmallCaps("About");got!="ᴀʙᴏᴜᴛ"{t.Fatalf("SmallCaps(About)=%q",got)}
 if got:=SmallCaps("Channel");got!="ᴄʜᴀɴɴᴇʟ"{t.Fatalf("SmallCaps(Channel)=%q",got)}
}
