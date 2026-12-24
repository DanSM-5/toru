local mp = require('mp')

-- Decode a query value of the stream url ('+' and %XX escapes)
local function unescape(s)
  s = s:gsub('%+', ' ')
  return (s:gsub('%%(%x%x)', function (hex)
    return string.char(tonumber(hex, 16))
  end))
end

mp.register_event('file-loaded', function ()
  local media_title = mp.get_property('media-title')
  local filename = mp.get_property('filename')
  -- Read the full url: filename drops everything before the last '/'
  local url = mp.get_property('path', '')
  local filepath = string.match(url, '[?&]filepath=([^&]+)')

  if filepath and media_title == filename then
    filepath = unescape(filepath)
    mp.msg.info(string.format('[toru] "%s" -> "%s"', media_title, filepath))
    mp.set_property('force-media-title', filepath)
  end
end)
