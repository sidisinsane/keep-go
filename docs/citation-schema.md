











## <a name="https://raw.githubusercontent.com/sidisinsane/keep-go/main/schema/keep-citation.schema.json"></a>Keep Citation

Referenced by Schema ID: <a href="#"></a>

| Key | Type | Description | Default | Examples | Extra |
|-----|------|-------------|---------|----------|-------|
| `accessed` | `string` | The date the online resource was consulted, in ISO 8601 YYYY-MM-DD format. Required by Chicago for websites when no publication date is available. Chicago 18th ed. 15.50. |  |  |  |
| `author` | `string` | The author(s) of the cited work. Use a single string for one author (Last, First) or multiple authors as a free-form string following Chicago convention. For corporate or organisational authors, use the organisation name. Chicago 18th ed. 14.11–14.23. |  |  |  |
| `container_title` | `string` | The title of the larger work containing the cited item. For 'chapter', the book title. For 'article', the journal name. For 'newspaper', the newspaper name. Chicago 18th ed. 14.7, 15.4, 15.47. |  |  |  |
| `edition` | `string` | The edition of the work, if not the first. Use a free-form string, e.g. '2nd ed.' or 'rev. ed.'. Chicago 18th ed. 14.34. |  |  |  |
| `editor` | `string` | The editor(s) of the containing work. Primarily used for 'chapter' (the editor of the book in which the chapter appears) and edited collections. Chicago 18th ed. 14.7, 14.26. |  |  |  |
| `issue` | `string` | The issue number of a journal or periodical. Chicago 18th ed. 15.5. |  |  |  |
| `note` | `string` | Any additional bibliographic information that does not fit the available fields, rendered as a free-form annotation. Chicago 18th ed. 14.4. |  |  |  |
| `number` | `string` | The identifier of a standard or technical report, e.g. 'ISO/IEC 19845' or 'OASIS UBL v2.4'. Chicago 18th ed. 14.60. |  |  |  |
| `organisation` | `string` | The issuing or sponsoring organisation for standards and technical reports, e.g. 'ISO', 'OASIS', 'EDItEUR'. Chicago 18th ed. 14.60. |  |  |  |
| `pages` | `string` | The page range of the cited portion. Use a free-form string, e.g. '45–67' or '45–67, 102'. Chicago 18th ed. 14.7, 15.5. |  |  |  |
| `place` | `string` | The city of publication. Chicago 18th ed. 14.37. |  |  |  |
| `publisher` | `string` | The name of the publisher. Chicago 18th ed. 14.37. |  |  |  |
| `title` | `string` | **The title of the specific work being cited. For 'chapter', this is the chapter title. For 'article', this is the article title. Chicago 18th ed. 14.2, 14.7, 15.4.** |  |  |  |
| `translator` | `string` | The translator of the work, if applicable. Chicago 18th ed. 14.27. |  |  |  |
| `type` | `string` | **The category of the cited source. Determines which fields are relevant. Based on Chicago 18th ed. chapters 14 (books), 15 (periodicals and websites).** |  |  |  |
| `url` | `string` | A stable URL or permalink for the source. For DOIs, use the full URL form: https://doi.org/10.xxxx/xxxxx. Chicago 18th ed. 15.9, 15.50. |  |  |  |
| `volume` | `string` | The volume number of a multivolume work or journal. Chicago 18th ed. 14.36, 15.5. |  |  |  |
| `year` | `integer` | The year of publication or last significant update. For websites, the year the page was last modified if known. Chicago 18th ed. 14.38, 15.50. |  |  |  |

