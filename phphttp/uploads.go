package phphttp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/url"
	"path"
	"strconv"
	"strings"
)

type uploadSet struct {
	metadata [][]string
	bodies   [][]byte
}

// The caller has already limited the whole request to 2 MiB. Read parts
// directly so an empty filename is distinguishable from a text field.
func multipartFields(body []byte, boundary string) (string, uploadSet, error) {
	reader := multipart.NewReader(bytes.NewReader(body), boundary)
	values := url.Values{}
	var files uploadSet
	array := map[string]bool{}
	for i := 0; ; i++ {
		part, err := reader.NextPart()
		if err == io.EOF {
			return values.Encode(), files, nil
		}
		if err != nil {
			return "", uploadSet{}, err
		}
		if i >= 1000 {
			return "", uploadSet{}, fmt.Errorf("too many form fields")
		}
		key := part.FormName()
		data, err := io.ReadAll(part)
		if err != nil {
			return "", uploadSet{}, err
		}
		if key == "" {
			continue
		}
		_, params, err := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
		if err != nil {
			return "", uploadSet{}, err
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
				return "", uploadSet{}, fmt.Errorf("invalid nested file field")
			}
			rest, nested = strings.CutPrefix(tail, "[")
		}
		if len(files.metadata) >= 20 || strings.ContainsAny(base, "[]") || base == "" {
			return "", uploadSet{}, fmt.Errorf("unsupported file field")
		}
		norm := strings.NewReplacer(".", "_", " ", "_").Replace(base)
		if old, ok := array[norm]; ok && old != (base != key) {
			return "", uploadSet{}, fmt.Errorf("mixed upload fields")
		}
		array[norm] = base != key
		filename := path.Base(strings.ReplaceAll(full, "\\", "/"))
		if full == "" {
			filename = ""
		}
		if filename != "" {
			files.bodies = append(files.bodies, data)
		}
		files.metadata = append(files.metadata, []string{key, filename, full, part.Header.Get("Content-Type"), strconv.Itoa(len(data))})
	}
}

const uploadPrelude = `
$_FILES=[];
$next=0;
foreach ($uploads as [$field,$file,$full,$type,$size]) {
    $indices=explode('[',$field);
    $key=str_replace([' ','.'],'_',array_shift($indices));
    $tmp=$file===''?UPLOAD_ERR_NO_FILE:($__gphp_paths[$next++]??UPLOAD_ERR_CANT_WRITE);
    $valid=is_string($tmp);
    $info=['name'=>$file,'full_path'=>$full,'type'=>$file===''?'':$type,
       'tmp_name'=>$valid?$tmp:'','error'=>$valid?UPLOAD_ERR_OK:$tmp,
       'size'=>$valid?(int)$size:0];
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
unset($uploads,$indices,$index,$field,$file,$full,$type,$key,$size,$__gphp_paths,$next,$tmp,$valid,$info,$k,$v);
`

// The separately pinned SDK predates the startup field. Retain its ordinary
// tmpfile streams only when the guest did not supply SAPI registrations.
func legacyUploadPrelude(bodies [][]byte) string {
	// JSON encodes byte slices as base64 without PHP string delimiters.
	data, _ := json.Marshal(bodies)
	return `
if (!isset($__gphp_paths)) {
    $__gphp_paths=[];
    foreach(json_decode('` + string(data) + `') as $encoded) {
        $bytes=base64_decode($encoded);
        $handle=tmpfile();
        if (!$handle) { $__gphp_paths[]=UPLOAD_ERR_NO_TMP_DIR; continue; }
        $GLOBALS['__gphp_uploads'][]=$handle;
        $__gphp_paths[]=fwrite($handle,$bytes)===strlen($bytes)
            ?stream_get_meta_data($handle)['uri']:UPLOAD_ERR_CANT_WRITE;
    }
    unset($bytes,$encoded,$handle);
}
`
}
