local active, events, binding, calls
local function setup()
    active, events, calls = nil, {}, 0
    hl = {
        get_active_window = function() return active end,
        exec_cmd = function(command)
            assert(command == "reconcile")
            calls = calls + 1
        end,
        on = function(name, callback) events[name] = callback end,
        bind = function(key, callback, options)
            assert(key == "CTRL + space" and options.dont_inhibit)
            binding = callback
        end,
    }
    dofile("contrib/ibus/memory.lua")({ reconcile = "reconcile" })
end

local function focus(class)
    active = class and { class = class } or nil
    events["window.active"]()
end

local function target(expected)
    assert(hypr_input_switcher_ibus_target() == expected)
end

setup()
focus("A")
target("xkb:us::eng")
binding()
binding() -- two intentional presses before any worker has run
target("typing-booster")
binding()
target("xkb:us::eng")
binding()
target("rime")
focus("B")
target("xkb:us::eng")
binding()
binding()
target("typing-booster")
focus("A")
target("rime")
local count = calls
for _, candidate in ipairs({ "ibus-ui-gtk3", "Ibus-ui-gtk3" }) do
    focus(candidate)
    target("")
    binding()
end
-- Special windows can omit the class or expose a non-string value.
for _, window in ipairs({ {}, { class = 123 }, { class = "" } }) do
    active = window
    events["window.active"]()
    target("")
    binding()
end
focus(nil)
target("")
focus("A")
target("rime")
assert(calls == count + 1, "returning from transient focus must reconcile once")
focus("B")
target("typing-booster")
setup()
focus("A")
target("xkb:us::eng")
local start = calls
events["config.reloaded"]()
assert(calls == start + 1)
target("xkb:us::eng")
local install = dofile("contrib/ibus/memory.lua")
assert(not pcall(install, { reconcile = "reconcile", engines = {} }))
assert(not pcall(install, { reconcile = "reconcile", engines = { "rime", "rime" } }))
assert(not pcall(install, { reconcile = "reconcile", engines = { "invalid engine" } }))
print("IBus memory tests passed")
