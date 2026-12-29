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
		base := strings.TrimSuffix(key, "[]")
		if len(rows) >= 20 || strings.ContainsAny(base, "[]") || base == "" {
			return "", nil, fmt.Errorf("unsupported file field")
		}
		norm := strings.NewReplacer(".", " ", "_", " ").Replace(base)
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
    $array=str_ends_with($field,'[]');
    $key=str_replace([' ','.'],'_', $array?substr($field,0,-2):$field);
    $bytes=base64_decode($encoded);
    $handle=$file===''?false:tmpfile();
    $valid=$handle && fwrite($handle,$bytes)===strlen($bytes);
    $info=['name'=>$file,'full_path'=>$full,'type'=>$file===''?'':$type,
       'tmp_name'=>$valid?stream_get_meta_data($handle)['uri']:'',
       'error'=>$valid?UPLOAD_ERR_OK:($file===''?UPLOAD_ERR_NO_FILE:($handle?UPLOAD_ERR_CANT_WRITE:UPLOAD_ERR_NO_TMP_DIR)),
       'size'=>$valid?strlen($bytes):0];
    if ($handle) $GLOBALS['__gphp_uploads'][]=$handle;
    if (!$array) $_FILES[$key]=$info;
    else foreach ($info as $k=>$v) $_FILES[$key][$k][]=$v;
}
unset($uploads,$array,$field,$file,$full,$type,$key,$encoded,$bytes,$handle,$valid,$info,$k,$v);
`
