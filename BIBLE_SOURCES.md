# Bible text sources and licenses

The bundled databases were created from the eBible.org VPL/SQL distributions.
Their verse texts were imported into SQLite and book metadata was added. The
verses retain the text and markup of those distributions; the Schlachter VPL
XML includes an empty Matthew 21:44 entry which is not included in the SQL
import. Importing the data and adding book metadata do not imply endorsement
by the original licensors.

- **Schlachter 1951 (`sch_esword`)**: © 1951 Genfer Bibelgesellschaft (Geneva Bible Society). Translation by Franz-Eugen Schlachter, revised in 1951 by Genfer Bibelgesellschaft. [Source and attribution](https://ebible.org/find/details.php?id=deu1951). Licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
- **Berean Standard Bible (`bsb_esword`)**: Public domain; contributor BSB Publishing, LLC. [Source](https://ebible.org/find/details.php?id=engbsb).
- **Louis Segond 1910 (`fra_esword`)**: Public domain; translated by Louis Segond. [Source](https://ebible.org/find/details.php?id=fraLSG).
- **SBL Greek New Testament (`sbl_esword`)**: © 2010 Society of Biblical Literature and Logos Bible Software. The Greek New Testament: SBL Edition. [Source and attribution](https://ebible.org/find/details.php?id=grcsbl); [upstream](https://github.com/Faithlife/SBLGNT). Licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
- **Westminster Leningrad Codex (`wlc_esword`)**: The WLC text is public domain. The source notes that lemma and morphology data are licensed under [CC BY-SA 3.0](https://creativecommons.org/licenses/by-sa/3.0/); credit Open Scriptures Hebrew Bible Project. [Source](https://ebible.org/find/details.php?id=hboWLC). Some verse texts retain source markup.

## Verse of the Day data

- The [Verse of the Day dataset](https://bible.helloao.org/docs/reference/datasets/) is © 2022 AO Lab, provided under the MIT License. The dataset was downloaded from `https://bible.helloao.org/api/d/verse-of-the-day/verses.json` and is included without changes. Its license is in `data/helloao-LICENSE.txt` and in the image at `licenses/helloao-LICENSE.txt`.
- The English-to-Hebrew versification mapping is derived from TVTMS by STEP Bible / Tyndale House Cambridge under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), via the `@metaxia/scriptures-source-stepbible-versification` 0.1.1 package. Data provided by STEP Bible (www.STEPBible.org); original work by Tyndale House, Cambridge. The mapping was reformatted and restricted to the English-to-Masoretic mappings, with book names replaced by their codes. The package license and attribution are in `data/versification-LICENSE.txt` and in the image at `licenses/versification-LICENSE.txt`.
