.PHONY: avif

ARCH_DRAWIO := $(wildcard *.drawio)
ARCH_AVIF := $(ARCH_DRAWIO:.drawio=.avif)
ARCH_PNG := $(ARCH_DRAWIO:=.png)

avif: $(ARCH_AVIF)

%.avif: %.drawio
	drawio -x -f png -o $<.png $<
	avifenc -q 50 -s 6 $<.png $@

clean:
	rm -f $(ARCH_PNG) $(ARCH_AVIF)
