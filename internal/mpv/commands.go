package mpv

import (
	"errors"
	"strconv"
)

func (c *Controller) withPlayback(run func(*actor) error) error {
	return c.send(func(a *actor) error {
		if a.b == nil || !a.s.Active {
			return ErrInactive
		}
		before := a.s
		err := run(a)
		a.updateSnapshot(before)
		return err
	})
}

func (a *actor) set(name, value string) error {
	if err := a.b.set(name, value); err != nil {
		return err
	}
	a.cfg.settings[name] = value
	if isObservedProperty(name) {
		a.cacheProperty(name, a.b.get(name))
	}
	return nil
}

func (a *actor) applyOptions(options []option) error {
	for _, p := range options {
		if err := a.set(p.name, p.value); err != nil {
			return err
		}
	}
	return nil
}

func (c *Controller) set(name, value string) error {
	return c.withPlayback(func(a *actor) error { return a.set(name, value) })
}

func (c *Controller) setNumber(name string, value float64) error {
	if !finite(value) {
		return errors.New("invalid " + name)
	}
	return c.set(name, number(value))
}

func (c *Controller) SetPaused(paused bool) error { return c.set("pause", yesNo(paused)) }

func (c *Controller) TogglePause() error {
	return c.withPlayback(func(a *actor) error {
		paused := a.s.Paused
		if value, ok := a.b.get("pause").(bool); ok {
			paused = value
		}
		return a.set("pause", yesNo(!paused))
	})
}

func (c *Controller) seek(seconds float64, mode string) error {
	if !finite(seconds) {
		return errors.New("invalid seek position")
	}
	return c.withPlayback(func(a *actor) error { return a.b.command("seek", number(seconds), mode+"+exact") })
}

func (c *Controller) SeekAbsolute(seconds float64) error { return c.seek(max(0, seconds), "absolute") }
func (c *Controller) SeekRelative(seconds float64) error { return c.seek(seconds, "relative") }

func (c *Controller) SetVolume(volume float64) error {
	if !finite(volume) {
		return errors.New("invalid volume")
	}
	return c.setNumber("volume", clamp(volume, 0, 100))
}
func (c *Controller) SetMuted(muted bool) error { return c.set("mute", yesNo(muted)) }

func (c *Controller) SetSpeed(speed float64) error {
	if speed < 0.01 || speed > 100 {
		return errors.New("invalid playback speed")
	}
	return c.setNumber("speed", speed)
}

func (c *Controller) SetAudioTrack(id int) error   { return c.set("aid", trackOption(id)) }
func (c *Controller) SetPrimarySub(id int) error   { return c.set("sid", trackOption(id)) }
func (c *Controller) SetSecondarySub(id int) error { return c.set("secondary-sid", trackOption(id)) }

func (c *Controller) AddExternalSub(sub ExternalSub) error {
	if err := validateSub(sub); err != nil {
		return err
	}
	return c.withPlayback(func(a *actor) error {
		a.cfg.req.ExternalSubURLs = append(a.cfg.req.ExternalSubURLs, sub)
		if a.s.FileLoaded {
			a.subQueue = append(a.subQueue, sub)
			a.nextSubtitle()
		}
		return nil
	})
}

func (c *Controller) SetSubDelay(seconds float64) error { return c.setNumber("sub-delay", seconds) }
func (c *Controller) SetSecondarySubDelay(seconds float64) error {
	return c.setNumber("secondary-sub-delay", seconds)
}
func (c *Controller) SetAudioDelay(seconds float64) error { return c.setNumber("audio-delay", seconds) }

func (c *Controller) SetSubtitleStyle(style SubtitleStyleOptions) error {
	options, err := subtitleOptions(style)
	if err != nil {
		return err
	}
	return c.withPlayback(func(a *actor) error { return a.applyOptions(options) })
}

func (c *Controller) SetHWDec(mode string) error {
	value, err := hwdecMode(mode)
	if err != nil {
		return err
	}
	return c.withPlayback(func(a *actor) error {
		if err := a.b.set("hwdec", value); err != nil {
			return err
		}
		if a.cfg.req.HWDec != value {
			a.triedHW = false
		}
		a.cfg.req.HWDec, a.s.HWDec = value, value
		return nil
	})
}

// SetColorPipeline updates display mapping and color controls during playback.
func (c *Controller) SetColorPipeline(config ColorPipelineConfig) error {
	config, err := normalizeColorPipeline(config)
	if err != nil {
		return err
	}
	return c.withPlayback(func(a *actor) error {
		previous := colorPipelineOptions(a.cfg.req.ColorPipeline, a.cfg.adjust, a.cfg.vo)
		next := colorPipelineOptions(config, a.cfg.adjust, a.cfg.vo)
		if err := a.replaceOptions(previous, next); err != nil {
			return err
		}
		a.cfg.req.ColorPipeline, a.s.ColorPipeline = config, config
		return nil
	})
}

// replaceOptions applies matching option lists and reverts successful writes
// if a later native property rejects its new value.
func (a *actor) replaceOptions(previous, next []option) error {
	for i, p := range next {
		if previous[i] == p {
			continue
		}
		if err := a.b.set(p.name, p.value); err != nil {
			for j := i - 1; j >= 0; j-- {
				old := previous[j]
				if old != next[j] {
					err = errors.Join(err, a.b.set(old.name, old.value))
				}
			}
			return err
		}
	}
	return nil
}

func (c *Controller) SetVideoAdjust(adjust VideoAdjust) error {
	options, err := adjustOptions(adjust)
	if err != nil {
		return err
	}
	return c.withPlayback(func(a *actor) error {
		mode := a.cfg.req.ColorPipeline.ColorMode
		previous, _ := adjustOptions(a.cfg.adjust)
		previous = append(previous, colorAdjustOptions(mode, a.cfg.adjust)...)
		next := append(options, colorAdjustOptions(mode, adjust)...)
		if err := a.replaceOptions(previous, next); err != nil {
			return err
		}
		a.cfg.adjust = adjust
		return nil
	})
}

func (c *Controller) SetChapter(index int) error {
	if index < 0 {
		return errors.New("invalid chapter index")
	}
	return c.withPlayback(func(a *actor) error { return a.b.set("chapter", strconv.Itoa(index)) })
}

// SaveScreenshot writes the current video frame and subtitles to the given path.
func (c *Controller) SaveScreenshot(path string) error {
	return c.withPlayback(func(a *actor) error { return a.b.command("screenshot-to-file", path, "subtitles") })
}

func (c *Controller) Stop() error {
	return c.send(func(a *actor) error {
		if a.b != nil {
			a.finish(EndStop, nil)
		}
		return nil
	})
}
