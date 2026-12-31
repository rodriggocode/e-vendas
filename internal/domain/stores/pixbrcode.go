package stores

import (
	"fmt"
	"strings"
	"unicode"
)

// BuildPixBRCode monta o BR Code (copia e cola) estatico e reutilizavel
// do Pix a partir da chave da loja: Payload Format 01, iniciacao 11
// (estatico/reutilizavel), GUI br.gov.bcb.pix, moeda BRL (986).
// Valor e opcional (nil = QR sem valor, cliente digita no banco);
// o txid vai no subcampo 05 do campo 62, com "***" como placeholder
// do QR estatico sem transacao vinculada.
// A confirmacao automatica de pagamento NAO vem daqui: ela exige a
// cobranca dinamica do PSP + webhook (a compilacao desta string, por
// si so, nao avisa o sistema de que houve pagamento).
func BuildPixBRCode(pixKey, receiverName, city string, amountCents *int64) (string, error) {
	pixKey = strings.TrimSpace(pixKey)
	if pixKey == "" {
		return "", fmt.Errorf("chave pix vazia")
	}

	merchantAccount := brTLV("00", "br.gov.bcb.pix") + brTLV("01", pixKey)

	payload := brTLV("00", "01") +
		brTLV("01", "11") +
		brTLV("26", merchantAccount) +
		brTLV("52", "0000") +
		brTLV("53", "986")

	if amountCents != nil {
		if *amountCents <= 0 {
			return "", fmt.Errorf("valor do pix invalido")
		}
		amount := fmt.Sprintf("%d.%02d", *amountCents/100, *amountCents%100)
		payload += brTLV("54", amount)
	}

	payload += brTLV("58", "BR") +
		brTLV("59", normalizePixField(receiverName, 25, "RECEBEDOR")) +
		brTLV("60", normalizePixField(city, 15, "BRASIL")) +
		brTLV("62", brTLV("05", "***")) +
		"6304"

	return payload + fmt.Sprintf("%04X", crc16CCITT(payload)), nil
}

func brTLV(id, value string) string {
	return fmt.Sprintf("%s%02d%s", id, len(value), value)
}

var pixFieldAccents = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"ç", "c", "ñ", "n",
	"Á", "A", "À", "A", "Â", "A", "Ã", "A", "Ä", "A",
	"É", "E", "È", "E", "Ê", "E", "Ë", "E",
	"Í", "I", "Ì", "I", "Î", "I", "Ï", "I",
	"Ó", "O", "Ò", "O", "Ô", "O", "Õ", "O", "Ö", "O",
	"Ú", "U", "Ù", "U", "Û", "U", "Ü", "U",
	"Ç", "C", "Ñ", "N",
)

// normalizePixField deixa o campo no formato que os bancos esperam no
// BR Code: maiusculas sem acento, so letras/digitos/espaco, truncado
// no tamanho do campo (nome 25, cidade 15).
func normalizePixField(s string, max int, fallback string) string {
	s = pixFieldAccents.Replace(strings.ToUpper(strings.TrimSpace(s)))
	var b strings.Builder
	lastSpace := true // tambem corta espaco inicial
	for _, r := range s {
		switch {
		case r >= 'A' && r <= 'Z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			lastSpace = false
		case unicode.IsSpace(r):
			if !lastSpace {
				b.WriteRune(' ')
				lastSpace = true
			}
		}
	}
	out := strings.TrimSpace(b.String())
	if runes := []rune(out); len(runes) > max {
		out = strings.TrimSpace(string(runes[:max]))
	}
	if out == "" {
		return fallback
	}
	return out
}

// crc16CCITT: CRC16-CCITT-FALSE (polinomio 0x1021, valor inicial
// 0xFFFF) exigido pelo campo 63 do BR Code.
func crc16CCITT(s string) uint16 {
	crc := uint16(0xFFFF)
	for i := 0; i < len(s); i++ {
		crc ^= uint16(s[i]) << 8
		for bit := 0; bit < 8; bit++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}
