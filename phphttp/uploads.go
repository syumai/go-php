package phphttp

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/url"
	"path"
	"strings"
)

// The caller has already limited the whole request to 2 MiB. Read parts
// directly so an empty filename is distinguishable from a text field.
func multipartFields(body []byte, boundary string) (string, [][]string, error) {
	reader := multipart.NewReader(bytes.NewReader(body), boundary)
	values := url.Values{}
	var rows [][]string
	array := map[string]bool{}
	for i := 0; ; i++ {
		part, err := reader.NextPart()
		if err == io.EOF {
			return values.Encode(), rows, nil
		}
		if err != nil {
			return "", nil, err
		}
		if i >= 1000 {
			return "", nil, fmt.Errorf("too many form fields")
		}
		key := part.FormName()
		data, err := io.ReadAll(part)
		if err != nil {
			return "", nil, err
		}
		if key == "" {
			continue
		}
		_, params, err := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
		if err != nil {
			return "", nil, err
		}
		full, file := params["filename"]
		if !file {
			values.Add(key, string(data))
			continue
		}
		base, rest, nested := strings.Cut(key, "[")
		for depth := 1; nested; depth++ {
			index, tail, ok := strings.Cut(rest, "]")
			if !ok || depth > 64 || strings.Contains(index, "[") || tail != "" && !strings.HasPrefix(tail, "[") {
				return "", nil, fmt.Errorf("invalid nested file field")
			}
			rest, nested = strings.CutPrefix(tail, "[")
		}
		if len(rows) >= 20 || strings.ContainsAny(base, "[]") || base == "" {
			return "", nil, fmt.Errorf("unsupported file field")
		}
		norm := strings.NewReplacer(".", "_", " ", "_").Replace(base)
		if old, ok := array[norm]; ok && old != (base != key) {
			return "", nil, fmt.Errorf("mixed upload fields")
		}
		array[norm] = base != key
		filename := path.Base(strings.ReplaceAll(full, "\\", "/"))
		if full == "" {
			filename = ""
		}
		rows = append(rows, []string{key, filename, full, part.Header.Get("Content-Type"), base64.StdEncoding.EncodeToString(data)})
	}
}

const uploadPrelude = `
$_FILES=[];
foreach ($uploads as [$field,$file,$full,$type,$encoded]) {
    $indices=explode('[',$field);
    $key=str_replace([' ','.'],'_',array_shift($indices));
    $bytes=base64_decode($encoded);
    $handle=$file===''?false:tmpfile();
    $valid=$handle && fwrite($handle,$bytes)===strlen($bytes);
    $info=['name'=>$file,'full_path'=>$full,'type'=>$file===''?'':$type,
       'tmp_name'=>$valid?stream_get_meta_data($handle)['uri']:'',
       'error'=>$valid?UPLOAD_ERR_OK:($file===''?UPLOAD_ERR_NO_FILE:($handle?UPLOAD_ERR_CANT_WRITE:UPLOAD_ERR_NO_TMP_DIR)),
       'size'=>$valid?strlen($bytes):0];
    if ($handle) $GLOBALS['__gphp_uploads'][]=$handle;
    foreach ($info as $k=>$v) {
        $slot=&$_FILES[$key][$k];
        foreach ($indices as $index) {
            if (!is_array($slot)) $slot=[];
            $index=substr($index,0,-1);
            if ($index==='') $slot=&$slot[];
            else $slot=&$slot[$index];
        }
        $slot=$v;
        unset($slot);
    }
}
unset($uploads,$indices,$index,$field,$file,$full,$type,$key,$encoded,$bytes,$handle,$valid,$info,$k,$v);
`
