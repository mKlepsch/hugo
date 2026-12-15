---
title: Wie mein Portfolio in ein 8-MB-Image passt
date: 2026-12-14T12:00:00+01:00
description: Mein ursprüngliches Porträt war größer als der ganze Container heute. Wie Hugo, ein kleiner Go-Server und Docker zusammenarbeiten.
tags: [Hugo, Docker, Go]
---

Mein Porträt hatte direkt aus der Kamera 6.720 × 4.480 Pixel und war rund 13 MB groß. Auf der Startseite nimmt es auf meinem Desktop knapp 440 Pixel in der Breite ein. Für dieses eine Bild hätte der Browser also mehr Daten laden müssen, als heute im gesamten Docker-Image stecken.

## Das Bild beim Bauen verkleinern

Zuerst lag das Foto im Ordner `static/`. Hugo kopiert Dateien von dort unverändert in die fertige Website. Jetzt liegt das Original unter `assets/images/`. Im Template lege ich fest, welche Größe ich tatsächlich ausliefern möchte.

~~~go-html-template
{{ with (resources.Get "images/portrait.jpg").Resize "1050x q85" }}
  <img src="{{ .RelPermalink }}" width="{{ .Width }}"
       height="{{ .Height }}" alt="Maximilian Klepsch">
{{ end }}
~~~

Die Breite von 1.050 Pixeln lässt etwas Spielraum für hochauflösende Displays. Das Original bleibt im Repository. Wenn ich später einen anderen Bildausschnitt brauche, kann ich wieder darauf zurückgreifen.

## Was im Container landet

Der Docker-Build hat drei Stufen. In der ersten erzeugt Hugo die Website mit beiden Sprachversionen. In der zweiten kompiliert Go den Dateiserver. Die letzte Stufe beginnt mit einem leeren Dateisystem und übernimmt nur die beiden Ergebnisse.

~~~dockerfile
FROM scratch
COPY --from=server /server /server
COPY --from=site /src/public /public
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/server"]
~~~

Der Go-Server braucht keine externen Bibliotheken zur Laufzeit. Dafür kompiliere ich ihn mit `CGO_ENABLED=0`. Im fertigen Container gibt es auch keine Shell. Wenn ich sehen will, ob der Server gestartet ist, lese ich die Logs direkt über Docker Compose.

## Einen Beitrag veröffentlichen

Für einen neuen Beitrag lege ich eine Markdown-Datei unter `content/blog/` an. Die deutsche und die englische Fassung teilen sich einen Ordner. Auf dem Heimserver reichen nach dem Aktualisieren des Repositorys diese beiden Befehle.

~~~sh
docker compose up -d --build
docker compose logs website
~~~

Bei einer reinen Textänderung kann Docker den bereits kompilierten Go-Server aus dem Cache übernehmen. Hugo baut die Seiten und den RSS-Feed neu. So erscheint der Beitrag auch automatisch auf der Startseite.
