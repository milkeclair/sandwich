package main

import "regexp"

func (list licenses) android() error {
	gradle, err := text("android/build.gradle")
	if err != nil {
		return err
	}

	pattern := regexp.MustCompile(`dependencies\s*\{\s*implementation '(androidx\.webkit:webkit:[\d.]+)'\s*\}`)

	match := pattern.FindStringSubmatch(gradle)
	if match == nil {
		return errLicense
	}

	apache, err := text("build/licenses/Apache-2.0.txt")
	if err != nil {
		return err
	}

	rdp, err := text("build/licenses/rdp.txt")
	if err != nil {
		return err
	}

	list[match[1]] = apache
	list[rdpName] = rdp + "\n" + apache

	return nil
}

func (list licenses) linux() error {
	notice, err := text("build/licenses/linux.txt")
	if err != nil {
		return err
	}

	lgpl, err := text("build/licenses/LGPL-2.1.txt")
	if err != nil {
		return err
	}

	list["Linux"] = notice + "\n" + lgpl
	pattern := regexp.MustCompile(`(?s)/\*\n \* Copyright.*?\*/`)

	for _, name := range []string{"virtual", "wlr", "output", "cursor"} {
		source, err := text("internal/device/input/virtual/" + name + ".inc")
		if err != nil {
			return err
		}

		block := pattern.FindString(source)
		if block == "" {
			return errLicense
		}

		list["Wayland "+name] = block
	}

	return nil
}
