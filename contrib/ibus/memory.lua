-- Hyprland 0.57+; call once from the Lua configuration.
-- The compositor owns intentional selections; the worker only applies them.
return function(options)
    local engines = options.engines or { "xkb:us::eng", "rime", "typing-booster" }
    assert(type(options.reconcile) == "string" and options.reconcile ~= "", "reconcile command is required")
    local seen = {}
    assert(#engines > 0, "at least one IBus engine is required")
    for _, engine in ipairs(engines) do
        assert(type(engine) == "string" and engine:match("^[A-Za-z0-9_:.%-]+$"),
            "invalid IBus engine name")
        assert(not seen[engine], "duplicate IBus engine name")
        seen[engine] = true
    end
    local remembered = {}
    local lastClass

    local function app()
        local window = hl.get_active_window()
        if not window or type(window.class) ~= "string" or window.class == ""
            or window.class:lower() == "ibus-ui-gtk3" then
            return nil
        end
        return window.class
    end

    -- Queried by the worker after taking its lock, not when it was launched.
    function hypr_input_switcher_ibus_target()
        local class = app()
        return class and engines[remembered[class] or 1] or ""
    end

    local function reconcile()
        hl.exec_cmd(options.reconcile)
    end

    local function focus()
        local class = app()
        if class ~= lastClass then
            lastClass = class
            if class then reconcile() end
        end
    end

    hl.on("window.active", focus)
    hl.bind(options.key or "CTRL + space", function()
        local class = app()
        if not class then return end
        -- Every press counts, even while the prior engine is still starting.
        remembered[class] = (remembered[class] or 1) % #engines + 1
        reconcile()
    end, { dont_inhibit = true })

    -- No engine operation at config parse time. IBus must be started normally.
    -- The next focus/shortcut is also an opportunity to apply the selection.
    hl.on("config.reloaded", function()
        lastClass = nil
        focus()
    end)
end
